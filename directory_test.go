package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestD3AuthorDirectory(t *testing.T) {
	tokens(t)
	root := t.TempDir()
	py, e := exec.LookPath("python")
	must(t, e)
	code := `def public(channel: str, option="private-test-default"):
    """private-test-docstring"""
    return channel
def restricted(secret="private-test-token"):
    return secret
`
	must(t, os.WriteFile(filepath.Join(root, "sample.py"), []byte(code), 0600))
	h, e := openHost(t.TempDir(), py, []Source{{"现场", root, "sample", []string{"public"}, nil}})
	must(t, e)
	directory := list(api(t, h, "GET", "directory", "author", nil, 200))
	path := "directory/" + text(dict(directory[0])["id"]) + "?module=sample&symbol="
	sig := dict(api(t, h, "GET", path+"public", "author", nil, 200))
	params := list(sig["parameters"])
	if sig["kind"] != "function" || len(params) != 2 || dict(params[0])["required"] != true || dict(params[1])["hasDefault"] != true {
		t.Fatal(sig)
	}
	denied := api(t, h, "GET", path+"restricted", "author", nil, 409)
	api(t, h, "POST", "directory", "author", obj{}, 409)
	api(t, h, "GET", "projects", "author", nil, 409)
	raw := string(bytesOf([]any{directory, sig, denied}))
	for _, s := range []string{"private-test", "restricted", filepath.Base(root), filepath.Base(py), os.Getenv("DIAG_ADMIN_TOKEN"), "def public", "docstring", "signatureFingerprint"} {
		if strings.Contains(raw, s) {
			t.Fatal("private metadata escaped")
		}
	}
	t.Log("public authorized parameters only; denied restricted symbol, mutation and administrative paths")
}
func TestD3SessionProjection(t *testing.T) {
	h, f := fixture(t)
	base := "flows/" + f.ID
	first := dict(api(t, h, "POST", base+"/checkout", "author", obj{"stamp": f.Stamp}, 200))
	peer := dict(api(t, h, "GET", base, "other", nil, 200))
	self := dict(api(t, h, "GET", base, "author", nil, 200))
	if first["Mine"] != true || self["Mine"] != true || peer["Mine"] == true || self["Lease"] != nil || peer["Lease"] != nil {
		t.Fatal("invalid ownership projection")
	}
	t.Log("checkout and reload identify session; no lease keys returned")
}
