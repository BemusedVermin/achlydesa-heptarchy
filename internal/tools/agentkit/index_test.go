package main

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// writeFiles writes each file, a slash-separated path under root, with its text.
func writeFiles(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, text := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestBuildIndex(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"tasks/M1-one/README.md": "---\nmilestone: M1\ntitle: One\norder: 10\nnote: \"Runs first.\"\n---\n# M1 · One\n",
		"tasks/M2-two/README.md": "---\nmilestone: M2\ntitle: Two\norder: 20\n---\n# M2 · Two\n",
		"tasks/M1-one/M1-01-first.md": "---\nid: M1-01\ntitle: First\nstatus: todo\nkind: feature\nsize: S\n" +
			"depends_on: [\"[[M1-02-second]]\"]\n---\n",
		"tasks/M1-one/M1-02-second.md": "---\nid: M1-02\ntitle: \"Second: a | b\"\nstatus: done\nkind: seam\nsize: M\n" +
			"depends_on: []\n---\n",
		"tasks/followups/M1-01.F1-later.md": "---\nid: M1-01.F1\ntitle: Later\nstatus: done\nkind: debt\n" +
			"milestone: M1\ndiscovered_by: \"[[M1-01-first]]\"\n---\n",
		"tasks/followups/M1-02.F1-open.md": "---\nid: M1-02.F1\ntitle: Open\nstatus: proposed\nkind: bug\n" +
			"milestone: unplanned\ndiscovered_by: \"[[M1-02-second]]\"\n---\n",
	})
	index, err := buildIndex(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"## M1 · One\n\nBrief: [M1-one/README.md](M1-one/README.md). Runs first.\n",
		"| [M1-02](M1-one/M1-02-second.md) | Second: a \\| b | done | seam | M | none |\n" +
			"| [M1-01](M1-one/M1-01-first.md) | First | todo | feature | S | M1-02 |\n",
		"| M2 · Two | [M2-two/README.md](M2-two/README.md) |\n",
		"| [M1-02.F1](followups/M1-02.F1-open.md) | Open | proposed | bug | unplanned | M1-02 |\n" +
			"| [M1-01.F1](followups/M1-01.F1-later.md) | Later | done | debt | M1 | M1-01 |\n",
	} {
		if !strings.Contains(index, want) {
			t.Errorf("the index lacks %q; it is:\n%s", want, index)
		}
	}
}

func TestBuildIndexRefusesALinkToNothing(t *testing.T) {
	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"tasks/M1-one/README.md":      "---\nmilestone: M1\ntitle: One\norder: 10\n---\n",
		"tasks/M1-one/M1-01-first.md": "---\nid: M1-01\nstatus: todo\ndepends_on: [\"[[nowhere]]\"]\n---\n",
	})
	if _, err := buildIndex(root); err == nil || !strings.Contains(err.Error(), "[[nowhere]]") {
		t.Errorf("buildIndex() error = %v, want one naming [[nowhere]]", err)
	}
}

func TestWikilinkLines(t *testing.T) {
	text := "---\ndepends_on: [\"[[M1-01-a]]\"]\n---\nSee [[glossary]].\nIn code: `[[fine]]`.\n```\n[[fine]]\n```\n"
	if got := wikilinkLines(text); !reflect.DeepEqual(got, []int{4}) {
		t.Errorf("wikilinkLines() = %v, want [4]", got)
	}
}
