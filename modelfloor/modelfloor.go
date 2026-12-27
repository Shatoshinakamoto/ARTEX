// Package modelfloor lets the operator require a minimum tool-call and instruction-following score
// before a model may drive an autonomous run (NEXUS plan row NBS-54).
//
// Inputs: three environment variables and one local JSON file, the output of `nexus-bench score`
// (nexus-engine). Only that public JSON is read; no code of the other project is linked, and no
// offensive benchmark is involved.
//
//	ARTEX_MODEL_FLOOR_SCORES       absolute path of the score report
//	ARTEX_MIN_TOOL_CALL            0..1, judged on bfcl and tau2-bench
//	ARTEX_MIN_INSTRUCTION          0..1, judged on ifeval and ifbench
//	ARTEX_MODEL_FLOOR_IMPORTED     "allow" also counts scores that are not runs on the network
//
// With neither minimum set the check is off.
//
// Security: deny by default once a minimum is set (CWE-636): an unreadable or malformed file, a bad
// setting, an unknown or ambiguous model, or a missing score refuses the model. The file is size
// capped, must be a plain file and every field used is range checked (CWE-20, CWE-400, CWE-59).
// Error texts name the model and the rule, never file contents or the path (CWE-209). Standard
// library only.
//
// Limit: models are matched by name, so this is a quality guard chosen by the operator, not a proof
// of which weights a provider serves.
package modelfloor

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

const (
	maxBytes   = 32 << 20
	maxReports = 200_000
	maxNames   = 16
	maxRows    = 512
)

// group is one required ability and the benchmarks that measure it.
type group struct {
	name       string
	setting    string
	benchmarks []string
}

var groups = []group{
	{"tool-call", "ARTEX_MIN_TOOL_CALL", []string{"bfcl", "tau2-bench"}},
	{"instruction-following", "ARTEX_MIN_INSTRUCTION", []string{"ifeval", "ifbench"}},
}

// Floor is the operator's rule, read once at start. A nil Floor allows every model.
type Floor struct {
	min    map[string]float64            // group name -> minimum
	models map[string]map[string]float64 // name key -> group name -> lowest counted value; nil map = ambiguous
	broken string                        // why the rule cannot be applied; refuses everything
}

var nameRun = regexp.MustCompile(`[^a-z0-9.]+`)

// nameKey is the part after the last "/", without a "#selector", lower case, with runs of other
// characters than letters, digits and "." turned into one "-" ("qwen2.5:7b" -> "qwen2.5-7b").
func nameKey(name string) string {
	name, _, _ = strings.Cut(name, "#")
	name = name[strings.LastIndex(name, "/")+1:]
	return strings.Trim(nameRun.ReplaceAllString(strings.ToLower(name), "-"), "-")
}

// FromEnv builds the rule from the settings. getenv is os.Getenv outside tests.
// It returns nil when no minimum is set. A wrong setting or file gives a Floor that refuses every
// model and says why, never one that is silently off.
func FromEnv(getenv func(string) string) *Floor {
	f := &Floor{min: map[string]float64{}}
	for _, g := range groups {
		text := strings.TrimSpace(getenv(g.setting))
		if text == "" {
			continue
		}
		v, err := strconv.ParseFloat(text, 64)
		// The comparison also rejects NaN.
		if err != nil || !(v >= 0 && v <= 1) {
			f.broken = g.setting + " must be a number from 0 to 1"
			return f
		}
		f.min[g.name] = v
	}
	if len(f.min) == 0 {
		return nil
	}
	imported := strings.TrimSpace(getenv("ARTEX_MODEL_FLOOR_IMPORTED"))
	if imported != "" && imported != "allow" {
		f.broken = `ARTEX_MODEL_FLOOR_IMPORTED must be empty or "allow"`
		return f
	}
	if err := f.load(getenv("ARTEX_MODEL_FLOOR_SCORES"), imported == "allow"); err != nil {
		f.broken = "ARTEX_MODEL_FLOOR_SCORES: " + err.Error()
	}
	return f
}

type report struct {
	Model      string   `json:"model"`
	Names      []string `json:"names"`
	Benchmarks []struct {
		Benchmark  string   `json:"benchmark"`
		Provenance string   `json:"provenance"`
		Value      *float64 `json:"value"`
	} `json:"benchmarks"`
}

// load reads the score report. imported also counts third-party and vendor figures (I1, I2);
// community claims (I3) never count.
func (f *Floor) load(path string, imported bool) error {
	if !filepath.IsAbs(path) {
		return errors.New("needs the absolute path of a score report")
	}
	// SECURITY: Lstat first, so a link, pipe or device is refused and cannot block the read (CWE-59).
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() {
		return errors.New("not a readable plain file")
	}
	file, err := os.Open(path)
	if err != nil {
		return errors.New("not a readable plain file")
	}
	defer file.Close()
	raw, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil || len(raw) > maxBytes {
		return errors.New("unreadable or larger than 32 MiB")
	}
	var doc struct {
		Reports []report `json:"reports"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil || len(doc.Reports) == 0 || len(doc.Reports) > maxReports {
		return errors.New("not a `nexus-bench score` report")
	}
	f.models = map[string]map[string]float64{}
	owner := map[string]string{}
	for _, r := range doc.Reports {
		if r.Model == "" || len(r.Model) > 200 || len(r.Names) > maxNames || len(r.Benchmarks) > maxRows {
			return errors.New("a model entry is malformed")
		}
		values := map[string]float64{}
		for _, row := range r.Benchmarks {
			counted := row.Provenance == "N1" || row.Provenance == "N2" ||
				(imported && (row.Provenance == "I1" || row.Provenance == "I2"))
			for _, g := range groups {
				for _, id := range g.benchmarks {
					if row.Benchmark != id || !counted {
						continue
					}
					if row.Value == nil || !(*row.Value >= 0 && *row.Value <= 1) {
						return errors.New("a benchmark value is outside 0 to 1")
					}
					// The lowest value of the group counts.
					if old, ok := values[g.name]; !ok || *row.Value < old {
						values[g.name] = *row.Value
					}
				}
			}
		}
		for _, name := range append([]string{r.Model}, r.Names...) {
			key := nameKey(strings.TrimPrefix(strings.TrimPrefix(name, "name:"), "id:"))
			if key == "" {
				continue
			}
			// SECURITY: one name for two different models is ambiguous and matches nothing (CWE-345).
			if other, seen := owner[key]; seen && other != r.Model {
				f.models[key] = nil
				continue
			}
			owner[key] = r.Model
			f.models[key] = values
		}
	}
	return nil
}

// Check returns nil when the model may drive a run, and otherwise why not.
func (f *Floor) Check(model string) error {
	if f == nil {
		return nil
	}
	if f.broken != "" {
		return fmt.Errorf("model floor: %s; no model may run", f.broken)
	}
	values, known := f.models[nameKey(model)]
	if !known {
		return fmt.Errorf("model floor: model %q has no scores in the report", model)
	}
	if values == nil {
		return fmt.Errorf("model floor: the name %q fits more than one model in the report", model)
	}
	for _, g := range groups {
		min, required := f.min[g.name]
		if !required {
			continue
		}
		have, ok := values[g.name]
		if !ok {
			return fmt.Errorf("model floor: model %q has no counted %s score (%s)", model, g.name, strings.Join(g.benchmarks, ", "))
		}
		if have < min {
			return fmt.Errorf("model floor: model %q scores %.3f on %s, under the minimum %.3f", model, have, g.name, min)
		}
	}
	return nil
}
