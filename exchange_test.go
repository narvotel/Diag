package main

import (
	"context"
	"designsoft.dev/sdk/studiobridge"
	"strings"
	"testing"
)

func TestPackageAndPublication(t *testing.T) {
	h, f := fixture(t)
	data := []byte("inspect-82")
	key := hash(data)
	must(t, h.putFile(key, data))
	n := lookup(f.Head, "cause")
	n.Meta["diag"] = obj{"attachments": []any{obj{"hash": key, "name": "reading.txt"}}, "slots": obj{"fetch": obj{"interface": "retired"}}, "parked": obj{"observation": "old"}}
	files, e := h.packageFlow(f)
	must(t, e)
	buf, e := archive(files)
	must(t, e)
	other, e := openHost(t.TempDir(), h.python, h.sources)
	must(t, e)
	copy, e := other.importPackage(buf)
	must(t, e)
	if _, e = other.asset(key); e != nil {
		t.Fatal(e)
	}
	if cfg(lookup(copy.Head, "cause"))["slots"] == nil {
		t.Fatal("working data lost")
	}
	issues, e := other.publish(context.Background(), &copy, "from package")
	must(t, e)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	cfg := cfg(lookup(copy.Head, "cause"))
	if cfg["slots"] != nil || cfg["parked"] != nil || len(list(cfg["attachments"])) != 1 {
		t.Fatal(cfg)
	}
	for name := range files {
		if strings.HasPrefix(name, "attachments/") {
			files[name] = []byte("mismatch")
		}
	}
	bad, e := archive(files)
	must(t, e)
	if _, e = other.importPackage(bad); e == nil {
		t.Fatal("attachment tamper accepted")
	}
	tr := start(t, h, f, "serial", nil)
	if _, e = h.codePackage(tr.ID); e == nil {
		t.Fatal("export must be explicit")
	}
	t.Log("isolated flow ZIP import, attachment hash, publication trim, unapproved export rejected")
}
func TestBranchOrderIsSemantic(t *testing.T) {
	a := sample().Head
	b := cast[studiobridge.Process](a)
	edges := b.Graph.Edges
	edges[1], edges[4] = edges[4], edges[1]
	x, _ := validate(a, "same")
	y, _ := validate(b, "same")
	d, e := x.SemanticDigest()
	must(t, e)
	other, e := y.SemanticDigest()
	must(t, e)
	if d == other {
		t.Fatal("candidate ordering ignored")
	}
}
func TestSerialRollbackCache(t *testing.T) {
	h, f := fixture(t)
	// A valid diagnostic loop. A second visit must not repeat collection.
	for i, e := range f.Head.Graph.Edges {
		if e.Source == "work" {
			f.Head.Graph.Edges[i].Target = "retry"
		}
	}
	n := node("retry", "jump", "复核", 300, 100)
	f.Head.Graph.Nodes = append(f.Head.Graph.Nodes, n)
	f.Head.Fields[n.ID] = []studiobridge.Field{{Key: "detail", Value: "复核工况"}}
	f.Head.Graph.Edges = append(f.Head.Graph.Edges, studiobridge.Edge{ID: uid(), Source: "retry", Target: "temperature", SourcePort: "default", TargetPort: "in", Kind: "exec"})
	for i, n := range f.Head.Graph.Nodes {
		if n.ID == "fixed" {
			f.Head.Graph.Nodes = append(f.Head.Graph.Nodes[:i], f.Head.Graph.Nodes[i+1:]...)
			break
		}
	}
	must(t, vocabulary.canonical(&f.Head))
	issues, e := h.publish(context.Background(), &f, "loop")
	must(t, e)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	must(t, h.save(&f))
	tr, e := h.start(context.Background(), f.ID, Command{Release: f.Releases[1].ID, Mode: "serial"})
	must(t, e)
	tr = answer(t, h, tr, "action", "default")
	tr = answer(t, h, tr, "action", "default")
	turn := todo(t, tr, "action")
	if turn.Node != "work" {
		t.Fatal(turn.Title)
	}
	var visits []*Visit
	for _, v := range tr.Visits {
		if v.Node == "temperature" {
			visits = append(visits, v)
		}
	}
	if len(visits) != 2 || dict(list(visits[1].Result["calls"])[0])["cached"] != true {
		t.Fatal("expected second fetch cache hit")
	}
	tr, e = h.update(context.Background(), tr.ID, Command{Action: "rollback", Target: visits[0].ID, Choice: "no", Reason: "复测"})
	must(t, e)
	if tr.Status != "escalated" {
		t.Fatal(tr.Status)
	}
	t.Log("same node visited twice, fetch cached, generation invalidated")
}
