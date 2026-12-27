package modelfloor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const good = `{"reports":[
 {"model":"bafyA","names":["Qwen2.5:7b"],"benchmarks":[
   {"benchmark":"bfcl","provenance":"N1","value":0.9},{"benchmark":"tau2-bench","provenance":"N2","value":0.7},
   {"benchmark":"ifeval","provenance":"N1","value":0.8}]},
 {"model":"bafyB","names":["vendor-only"],"benchmarks":[
   {"benchmark":"bfcl","provenance":"I2","value":0.99},{"benchmark":"ifeval","provenance":"I3","value":0.99}]},
 {"model":"bafyC","names":["twin"],"benchmarks":[]},
 {"model":"bafyD","names":["twin"],"benchmarks":[]}]}`

func floor(t *testing.T, body string, env map[string]string) *Floor {
	t.Helper()
	path := filepath.Join(t.TempDir(), "scores.json")
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, set := env["ARTEX_MODEL_FLOOR_SCORES"]; !set {
		env["ARTEX_MODEL_FLOOR_SCORES"] = path
	}
	return FromEnv(func(k string) string { return env[k] })
}

func refused(t *testing.T, f *Floor, model, part string) {
	t.Helper()
	if err := f.Check(model); err == nil || !strings.Contains(err.Error(), part) {
		t.Fatalf("%s: got %v, want a refusal with %q", model, err, part)
	}
}

func TestOffWithoutAMinimum(t *testing.T) {
	f := FromEnv(func(string) string { return "" })
	if f != nil || f.Check("anything") != nil {
		t.Fatal("must be off")
	}
}

// Only a minimum switches the check on: a report path or the imported setting alone, even a wrong
// one, changes nothing.
func TestOtherSettingsAloneSwitchNothingOn(t *testing.T) {
	for _, env := range []map[string]string{
		{"ARTEX_MODEL_FLOOR_SCORES": "/nonexistent"},
		{"ARTEX_MODEL_FLOOR_IMPORTED": "allow"},
		{"ARTEX_MODEL_FLOOR_IMPORTED": "nonsense", "ARTEX_MIN_TOOL_CALL": "  "},
	} {
		if FromEnv(func(k string) string { return env[k] }) != nil {
			t.Fatalf("%v switched the check on", env)
		}
	}
}

func TestLowestOfAGroupCounts(t *testing.T) {
	f := floor(t, good, map[string]string{"ARTEX_MIN_TOOL_CALL": "0.7", "ARTEX_MIN_INSTRUCTION": "0.8"})
	for _, name := range []string{"qwen2.5:7b", "ollama/Qwen2.5-7B#tier=apex", "bafyA"} {
		if err := f.Check(name); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	refused(t, floor(t, good, map[string]string{"ARTEX_MIN_TOOL_CALL": "0.71"}), "qwen2.5:7b", "under the minimum")
}

func TestUnknownAmbiguousAndImported(t *testing.T) {
	env := map[string]string{"ARTEX_MIN_TOOL_CALL": "0.5"}
	f := floor(t, good, env)
	refused(t, f, "never-measured", "no scores")
	refused(t, f, "", "no scores")
	refused(t, f, "twin", "more than one")
	refused(t, f, "vendor-only", "no counted tool-call")
	allowed := floor(t, good, map[string]string{"ARTEX_MIN_TOOL_CALL": "0.5", "ARTEX_MODEL_FLOOR_IMPORTED": "allow"})
	if err := allowed.Check("vendor-only"); err != nil {
		t.Fatal(err)
	}
	// A community claim (I3) never counts.
	refused(t, floor(t, good, map[string]string{"ARTEX_MIN_INSTRUCTION": "0.5", "ARTEX_MODEL_FLOOR_IMPORTED": "allow"}),
		"vendor-only", "no counted instruction-following")
}

func TestWrongSettingsAndFilesRefuseEverything(t *testing.T) {
	min := "ARTEX_MIN_TOOL_CALL"
	for _, env := range []map[string]string{
		{min: "1.5"}, {min: "NaN"}, {min: "high"},
		{min: "0.1", "ARTEX_MODEL_FLOOR_IMPORTED": "yes"},
		{min: "0.1", "ARTEX_MODEL_FLOOR_SCORES": ""},
		{min: "0.1", "ARTEX_MODEL_FLOOR_SCORES": "relative.json"},
		{min: "0.1", "ARTEX_MODEL_FLOOR_SCORES": os.TempDir()},
	} {
		refused(t, floor(t, good, env), "qwen2.5:7b", "no model may run")
	}
	for _, body := range []string{"", "[]", "{}", `{"reports":[{"model":""}]}`,
		`{"reports":[{"model":"a","benchmarks":[{"benchmark":"bfcl","provenance":"N1","value":2}]}]}`,
		`{"reports":[{"model":"a","benchmarks":[{"benchmark":"bfcl","provenance":"N1"}]}]}`} {
		refused(t, floor(t, body, map[string]string{min: "0.1"}), "a", "no model may run")
	}
}
