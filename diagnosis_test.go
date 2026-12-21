package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	sdk "designsoft.dev/sdk/studiobridge"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
func fixture(t *testing.T) (*Host, Flow) {
	t.Helper()
	python, e := exec.LookPath("python")
	must(t, e)
	h, e := openHost(t.TempDir(), python, []Source{benchSource()})
	must(t, e)
	f, e := h.example()
	must(t, e)
	return h, f
}
func start(t *testing.T, h *Host, f Flow, mode string, values obj) Trace {
	t.Helper()
	tr, e := h.start(context.Background(), f.ID, Command{Mode: mode, Release: f.Releases[0].ID, Limit: 2, Values: values})
	must(t, e)
	return tr
}
func todo(t *testing.T, tr Trace, want string) *Visit {
	t.Helper()
	for _, v := range tr.Visits {
		if v.Current && v.Status == want && v.Task != "" {
			return v
		}
	}
	t.Fatalf("need %s: %s", want, bytesOf(tr))
	return nil
}
func answer(t *testing.T, h *Host, tr Trace, kind, choice string) Trace {
	t.Helper()
	tr, e := h.update(context.Background(), tr.ID, Command{Action: "answer", Task: todo(t, tr, kind).Task, Choice: choice, Reason: "现场确认"})
	must(t, e)
	return tr
}
func TestStudioNativePolicy(t *testing.T) {
	f := sample()
	if _, issues := validate(f.Head, "v1"); len(issues) > 0 {
		t.Fatal(issues)
	}
	if len(vocabulary.Types) != 9 || len(vocabulary.Policy.Rules) != 88 {
		t.Fatal("catalog")
	}
	for _, a := range vocabulary.Types {
		for _, b := range vocabulary.Types {
			x, y := node("x", a.Key, "来源", 0, 0), node("y", b.Key, "目标", 200, 20)
			port := "default"
			if a.Key == "investigation" {
				port = "yes"
			}
			g := sdk.Graph{ID: "probe", Nodes: []sdk.Node{x, y}, Edges: []sdk.Edge{{ID: "e", Source: "x", Target: "y", SourcePort: port, TargetPort: "in", Kind: "exec"}}}
			blocks, _ := sdk.PolicyIssues(g, vocabulary.Policy)
			allow := !slices.ContainsFunc(blocks, func(i sdk.Issue) bool { return strings.Contains(i.Message, "禁止") || i.NodeID == "x" })
			rule := slices.IndexFunc(vocabulary.Policy.Rules, func(r sdk.ConnectionRule) bool { return r.From == a.Key && r.To == b.Key })
			if allow != (vocabulary.Policy.Rules[rule].State == "allow") {
				t.Errorf("policy %s -> %s: %v", a.Key, b.Key, blocks)
			}
		}
	}
	f.Head.Graph.Edges[0].Target = "fixed"
	f.Head.Graph.Nodes[0].Meta["operation"] = "jump"
	p, e := decodeDraft(bytesOf(obj{"projectId": f.ID, "revisionId": "1", "processes": []sdk.Process{f.Head}}), f.ID)
	must(t, e)
	_, issues := validate(p, "v2")
	if !slices.ContainsFunc(issues, func(i sdk.Issue) bool { return i.Code == "connection_rule" && i.NodeID == "fixed" }) {
		t.Fatalf("forged meta accepted %v", issues)
	}
	t.Log("9 types / 81 policy pairs; forged operation rejected by SDK", issues[0].Message)
}
func TestManualRestartRestore(t *testing.T) {
	h, f := fixture(t)
	// Manual must work without an interpreter or the original implementation.
	h.python = "disabled"
	h.sources = nil
	tr := start(t, h, f, "manual", nil)
	tr = answer(t, h, tr, "choice", "temperature")
	decision := todo(t, tr, "decision")
	tr = answer(t, h, tr, "decision", "yes")
	old := todo(t, tr, "action").Task
	h, e := openHost(h.dir, "disabled", nil)
	must(t, e)
	tr, e = h.update(context.Background(), tr.ID, Command{Action: "rollback", Target: decision.ID, Choice: "no", Reason: "复核判据"})
	must(t, e)
	if tr.Status != "escalated" || tr.Generation != 2 || tr.Visits[len(tr.Visits)-1].Node != "refer" {
		t.Fatal(string(bytesOf(tr)))
	}
	if _, e = h.update(context.Background(), tr.ID, Command{Action: "answer", Task: old, Choice: "default"}); e == nil {
		t.Fatal("stale review")
	}
	t.Log("manual, Python unavailable; restart -> checkpoint -> escalation; stale answer refused")
}
func TestAuto(t *testing.T) {
	h, f := fixture(t)
	tr := start(t, h, f, "serial", nil)
	if todo(t, tr, "action").Node != "work" || tr.Visits[1].Node != "temperature" || tr.Visits[1].Route != "yes" || len(list(tr.Visits[1].Result["calls"])) != 4 {
		t.Fatal(string(bytesOf(tr)))
	}
	tr = answer(t, h, tr, "action", "default")
	tr = answer(t, h, tr, "after_success", "continue")
	if tr.Status != "success" || tr.Visits[len(tr.Visits)-1].Node != "refer" {
		t.Fatal(string(bytesOf(tr)))
	}
	j, e := get[Journey](h.path("runs", tr.ID))
	must(t, e)
	if len(j.Jobs)+len(j.Source)+len(j.State) != 0 {
		t.Fatal("not released")
	}
	tr = start(t, h, f, "parallel", nil)
	if tr.Peak != 2 || todo(t, tr, "action").Node != "work" {
		t.Fatal(string(bytesOf(tr)))
	}
	tr = answer(t, h, tr, "action", "default")
	if tr.Status != "success" {
		t.Fatal(tr.Status)
	}
	tr = start(t, h, f, "serial", obj{"temperature": -1.0})
	if !strings.Contains(todo(t, tr, "failure").Reason, "量程") {
		t.Fatal(string(bytesOf(tr)))
	}
	if answer(t, h, tr, "failure", "finish").Status != "failed" {
		t.Error("failure not closed")
	}
	original, e := get[Flow](h.path("flows", f.ID))
	must(t, e)
	if string(bytesOf(original)) != string(bytesOf(f)) {
		t.Fatal("draft was mutated")
	}
	t.Log("category transparent; 4 slots, yes/no; serial continue, parallel peak 2, failure held; draft unchanged")
}
func TestVersionIsolationAndSwitch(t *testing.T) {
	h, f := fixture(t)
	tr := start(t, h, f, "manual", nil)
	old := todo(t, tr, "choice").Task
	tr, e := h.update(context.Background(), tr.ID, Command{Action: "switch", Mode: "serial"})
	must(t, e)
	if todo(t, tr, "action").Node != "work" {
		t.Fatal("switch")
	}
	if _, e = h.update(context.Background(), tr.ID, Command{Action: "answer", Task: old, Choice: "pressure"}); e == nil {
		t.Fatal("invalid task replay")
	}
	body := obj{"stamp": f.Stamp, "action": "save", "draft": obj{"projectId": f.ID, "revisionId": "r", "processes": []sdk.Process{f.Head}}}
	_, e = h.mutate(context.Background(), f.ID, body)
	must(t, e)
	if _, e = h.mutate(context.Background(), f.ID, body); e == nil {
		t.Fatal("stale edit")
	}
	h.sources = nil
	if other := start(t, h, f, "serial", nil); other.Status != "failed" {
		t.Fatal("revoked source used")
	}
	t.Log("manual -> serial; stale task, stale save, revoked module rejected")
}
func TestExternalContracts(t *testing.T) {
	dir := os.Getenv("DIAG_BEHAVIOR_FIXTURES")
	if dir == "" {
		t.Skip("set DIAG_BEHAVIOR_FIXTURES to a directory of public workflow examples")
	}
	python, e := exec.LookPath("python")
	must(t, e)
	for _, name := range []string{"category-showcase", "slot-showcase"} {
		t.Run(name, func(t *testing.T) {
			// Only the public exchange file and ordinary, external business modules are inputs.
			raw, e := read[obj](filepath.Join(dir, name, "workflow.json"))
			must(t, e)
			src := func(label, sub, module string, names ...string) Source {
				return Source{label, filepath.Join(dir, "slot-showcase", sub), module, names, nil}
			}
			h, e := openHost(t.TempDir(), python, []Source{
				src("示例数据源", "data_source", "feeder", "DataCenter", "DataCenter.fetch", "DataCenter.catalog"),
				src("示例处理展示", "analytics", "render", "Processor", "Processor.smooth", "Renderer", "Renderer.metrics", "Renderer.line", "Renderer.table", "Renderer.png"),
				src("示例判断", "judge", "rules", "Judge", "Judge.check", "Judge.describe"),
			})
			must(t, e)
			f, e := h.newFlow("", raw)
			must(t, e)
			issues, e := h.publish(context.Background(), &f, "public workflow")
			must(t, e)
			if len(issues) > 0 {
				t.Fatal(issues)
			}
			must(t, h.save(&f))
			if name == "slot-showcase" {
				tr := start(t, h, f, "serial", obj{"threshold": 20.0})
				tr = answer(t, h, tr, "decision", "no")
				if todo(t, tr, "decision").Node != "snapshot" {
					t.Fatal(string(bytesOf(tr)))
				}
				tr = answer(t, h, tr, "decision", "no")
				form := todo(t, tr, "parameters")
				_, err := h.update(context.Background(), tr.ID, Command{Action: "answer", Task: form.Task})
				if err == nil {
					t.Fatal("missing field accepted")
				}
				tr, err = h.update(context.Background(), tr.ID, Command{Action: "answer", Task: form.Task, Values: obj{"channel": "vibration", "points": 12.0}})
				must(t, err)
				if todo(t, tr, "decision").Node != "review" {
					t.Fatal(string(bytesOf(tr)))
				}
				types := []string{}
				for _, v := range tr.Visits {
					if view := dict(v.Result["view"]); view != nil {
						types = append(types, text(view["type"]))
						if view["type"] == "image" {
							_, err = h.asset(text(view["value"]))
							must(t, err)
						}
					}
				}
				if strings.Join(types, ",") != "table,line,image,metrics,text" {
					t.Fatal(types)
				}
				t.Log("threshold=20, corrected parameter, outputs", types)
			}
			for _, mode := range []string{"manual", "serial"} {
				tr := start(t, h, f, mode, nil)
				if tr.Status != "waiting" && tr.Status != "escalated" && tr.Status != "success" {
					t.Fatal(tr.Status, tr.Note)
				}
				for _, v := range tr.Visits {
					if v.Status == "failure" || (mode == "serial" && v.Kind == "category") || (mode == "manual" && len(list(v.Result["calls"])) > 0) {
						t.Fatal(v.Title, v.Status, v.Reason)
					}
					t.Log(mode, v.Title, v.Status, v.Route, v.Reason)
				}
			}
		})
	}
}

func TestBackgroundControl(t *testing.T) {
	h, f := fixture(t)
	tr, e := h.start(context.Background(), f.ID, Command{Mode: "serial", Release: f.Releases[0].ID, Background: true})
	must(t, e)
	if tr.Status != "running" {
		t.Fatal(tr.Status)
	}
	tr, e = h.update(context.Background(), tr.ID, Command{Action: "stop"})
	must(t, e)
	if tr.Status != "terminated" {
		t.Fatal(tr.Status)
	}
}
func TestSignatureAndStaleTasks(t *testing.T) {
	h, f := fixture(t)
	src, e := os.ReadFile("bench/meter.py")
	must(t, e)
	s := benchSource()
	s.Root = t.TempDir()
	must(t, os.WriteFile(filepath.Join(s.Root, "meter.py"), []byte(strings.Replace(string(src), "def over(reading, limit: float)", "def over(reading, limit: float, extra)", 1)), 0600))
	h.sources = []Source{s}
	tr := start(t, h, f, "serial", nil)
	if tr.Status != "failed" || !strings.Contains(tr.Note, "signature/changed") {
		t.Fatalf("%s %s", tr.Status, tr.Note)
	}
	tr = start(t, h, f, "manual", nil)
	task := todo(t, tr, "choice")
	if _, e = h.update(context.Background(), tr.ID, Command{Action: "switch", Mode: "serial"}); e == nil {
		t.Fatal("signature mismatch accepted")
	}
	cmd := Command{Task: task.Task, Action: "answer", Choice: "pressure"}
	_, e = h.update(context.Background(), tr.ID, cmd)
	must(t, e)
	if _, e = h.update(context.Background(), tr.ID, cmd); e == nil {
		t.Fatal("task reused")
	}
}

func TestPollingDuringCommit(t *testing.T) {
	path := filepath.Join(t.TempDir(), "record.json")
	must(t, write(path, bytesOf(Trace{ID: "running"})))
	done := make(chan error, 1)
	go func() {
		for i := 0; i < 300; i++ {
			trace, e := read[Trace](path)
			if e != nil {
				done <- e
				return
			}
			if trace.ID != "running" {
				done <- os.ErrInvalid
				return
			}
		}
		done <- nil
	}()
	for i := 1; i <= 40; i++ {
		must(t, write(path, bytesOf(Trace{ID: "running", Generation: i})))
	}
	must(t, <-done)
}

// Re-evaluate the host-specific projection whenever the SDK gains Diag operations.
func TestNativeProjectionBoundary(t *testing.T) {
	f := sample()
	_, issues := sdk.Project(sdk.Draft{ProjectID: f.ID, RevisionID: "capability", Processes: []sdk.Process{f.Head}})
	var missing []string
	for _, i := range issues {
		if i.Code == "unsupported_operation" {
			missing = append(missing, lookup(f.Head, i.NodeID).Kind)
		}
	}
	if !slices.Contains(missing, "investigation") {
		t.Fatalf("SDK capability changed; recheck domain adapter: %v", issues)
	}
	t.Log("studiobridge.Project unsupported_operation", missing)
}
