package server

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Autumn-27/artex/db"
	"github.com/Autumn-27/artex/modelfloor"
)

// TestModelFloorGatesEveryTaskModel: a task's model under the operator's floor is refused before a
// provider is handed out, on the task-chain path and on the global path; one at the floor runs.
func TestModelFloorGatesEveryTaskModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scores.json")
	body := `{"reports":[{"model":"good","benchmarks":[{"benchmark":"bfcl","provenance":"N1","value":0.9}]},
		{"model":"weak","benchmarks":[{"benchmark":"bfcl","provenance":"N1","value":0.1}]}]}`
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"ARTEX_MIN_TOOL_CALL": "0.5", "ARTEX_MODEL_FLOOR_SCORES": path}
	floor := modelfloor.FromEnv(func(k string) string { return env[k] })
	old := modelFloor
	modelFloor = func() *modelfloor.Floor { return floor }
	t.Cleanup(func() { modelFloor = old })

	m, err := NewManager(t.TempDir(), "")
	if err != nil {
		db.SkipPGUnavailable(t, err)
	}
	t.Cleanup(func() { _ = m.Close() })
	s := &Server{m: m, provByProfile: map[int64]*provEntry{}}

	for _, c := range []struct {
		model string
		ok    bool
	}{{"good", true}, {"weak", false}, {"unmeasured", false}} {
		id, err := m.pg.SaveProfile(&db.LLMProfile{
			Name: fmt.Sprintf("floor-%s-%d", c.model, time.Now().UnixNano()), Format: "openai",
			Model: c.model, APIKey: "test-key",
		})
		if err != nil {
			t.Fatal(err)
		}
		task, err := m.CreateTaskWithOptions("floor", c.model, db.TaskCreateOptions{LLMProfileIDs: []int64{id}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			_, _ = m.DeleteTask(task.ID, DeleteTaskOptions{})
			_ = m.pg.DeleteProfile(id)
		})
		sel, err := (&taskLLMRuntime{s: s, taskID: task.ID, agentKey: "worker"}).currentFor(context.Background())
		if c.ok && (err != nil || sel.provider == nil) {
			t.Fatalf("%s: provider=%v err=%v", c.model, sel.provider, err)
		}
		if !c.ok && (err == nil || !strings.Contains(err.Error(), "model floor") || sel.provider != nil) {
			t.Fatalf("%s: provider=%v err=%v, want a refusal", c.model, sel.provider, err)
		}
	}

	// A task without a chain falls back to the global model, which passes the same check.
	task, err := m.CreateTaskWithOptions("floor", "global", db.TaskCreateOptions{})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = m.DeleteTask(task.ID, DeleteTaskOptions{}) })
	s.llmOn, s.llmProv = true, &scriptedLLMProvider{}
	s.llmCfg.Model = "weak"
	if _, err := (&taskLLMRuntime{s: s, taskID: task.ID, agentKey: "planner"}).currentFor(context.Background()); err == nil ||
		!strings.Contains(err.Error(), "under the minimum") {
		t.Fatalf("global model: %v", err)
	}
}
