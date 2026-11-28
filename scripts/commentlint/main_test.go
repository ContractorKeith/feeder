package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestScanFindsCommentsButNotDirectivesOrStrings(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		path := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("internal/a/a.go", "//go:build linux\n\n// Package a.\npackage a\n\nconst url = \"https://x//y\" /* two\nlines */\n")
	write("scripts/run.sh", "#!/bin/sh\n# note\necho '# not a comment'\n")
	write("docs/examples/x.plist", "<plist>\n<!-- note -->\n</plist>\n")
	found, err := scan(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := []string{}
	for _, c := range found {
		got = append(got, c.Path+":"+c.Text)
	}
	want := "docs/examples/x.plist:<!-- note -->|internal/a/a.go:// Package a.|internal/a/a.go:/* two|internal/a/a.go:lines */|scripts/run.sh:# note"
	if strings.Join(got, "|") != want {
		t.Fatalf("got %q", strings.Join(got, "|"))
	}
}

func TestRatchetRejectsGrowthAndDemandsTightening(t *testing.T) {
	baseline, err := parseBaseline(strings.NewReader("a.go 2\nb.go 1\n"))
	if err != nil {
		t.Fatal(err)
	}
	found := []comment{{"a.go", 1, "// x"}, {"a.go", 2, "// y"}, {"c.go", 1, "// new"}}
	problems := check(baseline, count(found), found)
	joined := strings.Join(problems, "\n")
	if !strings.Contains(joined, "b.go: 0 comment lines, baseline still allows 1") || !strings.Contains(joined, "c.go:1: // new") || strings.Contains(joined, "a.go:") {
		t.Fatalf("problems:\n%s", joined)
	}
	next := lowered(baseline, map[string]int{"a.go": 3, "c.go": 5})
	if len(next) != 1 || next["a.go"] != 2 {
		t.Fatalf("update raised or kept stale entries: %v", next)
	}
	if _, err := parseBaseline(strings.NewReader("a.go 0\n")); err == nil {
		t.Fatal("zero allowance accepted")
	}
}
