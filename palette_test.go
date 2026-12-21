package main

import (
	"designsoft.dev/sdk/catalog"
	sc "designsoft.dev/sdk/studiocatalog"
	"testing"
)

func TestD5SlotMetadata(t *testing.T) {
	flag := sc.Port{Key: "alarm", Schema: sc.Schema{Type: "judgment"}}
	val := sc.Port{Key: "value", Schema: sc.Schema{Type: "number"}}
	result := sc.Port{Key: "result", Schema: sc.Schema{Type: "text"}}
	for _, c := range []struct {
		kind             catalog.CallKind
		out              []sc.Port
		role, view, want string
	}{
		{catalog.Constructor, nil, "", "", "constructs"},
		{catalog.InstanceMethod, []sc.Port{val}, "", "", "fetch"},
		{catalog.Function, []sc.Port{result}, "", "", "decide"},
		{catalog.Function, []sc.Port{flag, val}, "", "", "decide"},
		{catalog.Function, []sc.Port{flag, {Key: "ok", Schema: flag.Schema}}, "", "", "fetch"},
		{catalog.Function, []sc.Port{flag}, "process", "", "process"},
		{catalog.Function, []sc.Port{val}, "decide", "", "decide"},
		{catalog.InstanceMethod, nil, "fetch", "", "fetch"},
		{catalog.Constructor, nil, "decide", "", ""},
		{catalog.Function, nil, "bad", "", ""},
		{catalog.Function, nil, "constructs", "", ""},
		{catalog.Function, nil, "fetch", "table", ""},
		{catalog.Function, nil, "present", "html", ""},
	} {
		w := Wrapper{Spec: sc.InterfaceSpec{Kind: c.kind, PublicOutputs: c.out}, SlotRole: c.role, DefaultView: c.view}
		err := w.validateRole()
		if (err == nil) != (c.want != "") || err == nil && w.role() != c.want {
			t.Fatal(c, w.role(), err)
		}
	}
	for _, view := range []string{"", "metrics", "table", "line", "text", "image"} {
		w := Wrapper{Spec: sc.InterfaceSpec{Kind: catalog.Function}, SlotRole: "present", DefaultView: view}
		must(t, w.validateRole())
		if w.role() != "present" || w.DefaultView == "" || view != "" && w.DefaultView != view {
			t.Fatal(view)
		}
	}
	t.Log("legacy inference, explicit overrides, five views and invalid declarations checked")
}
func TestD5DirectoryDefaults(t *testing.T) {
	t.Setenv("DIAG_ADMIN_TOKEN", "test-only-d5")
	for _, v := range []any{0, false, []any{0, 1}, "temperature", obj{"a": false}} {
		if !publicDefault("value", v) {
			t.Fatal("lost public literal")
		}
	}
	for _, v := range []any{"C:\\private\\test.py", "/home/demo", "test-only-d5", obj{"nested": []any{obj{"password": "p"}}}} {
		if publicDefault("value", v) {
			t.Fatal("exposed private default")
		}
	}
	if publicDefault("secret", "demo") {
		t.Fatal("exposed secret")
	}
}
