package store

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func newTestStore(t *testing.T) *Store {
	t.Helper()
	return New(t.TempDir())
}

func TestResolvePath(t *testing.T) {
	s := newTestStore(t)

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{"simple relative md", "feature-hu-123.md", false},
		{"nested relative md", "team-a/feature-hu-123.md", false},
		{"path traversal", "../escape.md", true},
		{"deep path traversal", "a/../../escape.md", true},
		{"absolute path", "/etc/passwd", true},
		{"empty path", "", true},
		{"non-md extension", "summary.txt", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.resolve(tc.path)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got resolved path %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			rel, err := filepath.Rel(s.root, got)
			if err != nil {
				t.Fatalf("resolved path not under root: %v", err)
			}
			if rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				t.Fatalf("resolved path escapes root: %q", got)
			}
		})
	}
}

func TestSaveReadRoundTrip(t *testing.T) {
	s := newTestStore(t)
	content := "# PR Summary\n\n## Objetivo del PR\nCosa\n"

	if err := s.Save("feature-hu-123.md", content); err != nil {
		t.Fatalf("save failed: %v", err)
	}
	got, err := s.Read("feature-hu-123.md")
	if err != nil {
		t.Fatalf("read failed: %v", err)
	}
	if got != content {
		t.Fatalf("round trip mismatch:\nwant: %q\n got: %q", content, got)
	}
}

func TestSaveRejectsTraversal(t *testing.T) {
	s := newTestStore(t)
	if err := s.Save("../evil.md", "x"); err == nil {
		t.Fatal("expected traversal to be rejected")
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(s.root), "evil.md")); err == nil {
		t.Fatal("file was created outside store root")
	}
}

func TestUpdateSectionReplace(t *testing.T) {
	s := newTestStore(t)
	content := strings.Join([]string{
		"# PR Summary",
		"",
		"## Objetivo del PR",
		"texto objetivo",
		"",
		"## Cambios principales",
		"a",
		"b",
		"",
		"## Cambios colaterales",
		"c",
		"",
	}, "\n")
	if err := s.Save("f.md", content); err != nil {
		t.Fatal(err)
	}
	if err := s.Update("f.md", "Cambios principales", "x\n- y", "replace"); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Read("f.md")
	want := strings.Join([]string{
		"# PR Summary",
		"",
		"## Objetivo del PR",
		"texto objetivo",
		"",
		"## Cambios principales",
		"x\n- y",
		"",
		"## Cambios colaterales",
		"c",
		"",
	}, "\n")
	if got != want {
		t.Fatalf("replace mismatch:\nwant:\n%s\n\ngot:\n%s", want, got)
	}
}

func TestUpdateSectionAppend(t *testing.T) {
	s := newTestStore(t)
	content := "# PR Summary\n\n## Objetivo del PR\nbase\n"
	if err := s.Save("f.md", content); err != nil {
		t.Fatal(err)
	}
	if err := s.Update("f.md", "Objetivo del PR", "adicional", "append"); err != nil {
		t.Fatal(err)
	}
	got, _ := s.Read("f.md")
	want := "# PR Summary\n\n## Objetivo del PR\nbase\nadicional"
	if got != want {
		t.Fatalf("append mismatch:\nwant: %q\n got: %q", want, got)
	}
}

func TestUpdateSectionAppendsWhenMissing(t *testing.T) {
	s := newTestStore(t)
	content := "# PR Summary\n\n## Objetivo del PR\nbase\n"
	if err := s.Save("f.md", content); err != nil {
		t.Fatal(err)
	}
	err := s.Update("f.md", "Cambios colaterales", "nuevo", "replace")
	if err == nil {
		t.Fatal("expected error signalling section was appended")
	}
	got, _ := s.Read("f.md")
	want := "# PR Summary\n\n## Objetivo del PR\nbase\n\n## Cambios colaterales\nnuevo\n"
	if got != want {
		t.Fatalf("missing-section mismatch:\nwant: %q\n got: %q", want, got)
	}
}

func TestPath(t *testing.T) {
	s := newTestStore(t)
	full, err := s.Path("a/b.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	want := filepath.Join(s.root, "a", "b.md")
	if full != want {
		t.Fatalf("path mismatch: want %q got %q", want, full)
	}
}

func TestList(t *testing.T) {
	s := newTestStore(t)
	if err := s.Save("a.md", "1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Save("b/c.md", "2"); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(s.root, "b", "c.txt"), []byte("not-md"), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := s.List()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"a.md", "b/c.md"}
	if !reflect.DeepEqual(files, want) {
		t.Fatalf("list mismatch: want %v got %v", want, files)
	}
}
