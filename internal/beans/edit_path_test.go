package beans

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestActiveFilePathResolvesSymlinkTargets(t *testing.T) {
	project := t.TempDir()
	directory := filepath.Join(project, ".beans")
	if err := os.MkdirAll(filepath.Join(directory, "archive"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(project, ".beans.yml"), []byte("beans:\n  path: .beans\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	for _, test := range []struct {
		name    string
		target  string
		wantErr string
	}{
		{"active", filepath.Join(directory, "active.md"), ""},
		{"archived", filepath.Join(directory, "archive", "archived.md"), ErrBeanArchived.Error()},
		{"outside", filepath.Join(project, "outside.md"), "outside the beans directory"},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := os.WriteFile(test.target, nil, 0o644); err != nil {
				t.Fatal(err)
			}
			bean := Bean{ID: "linked", Path: test.name + "-link.md"}
			if err := os.Symlink(test.target, filepath.Join(directory, bean.Path)); err != nil {
				if runtime.GOOS == "windows" {
					t.Skipf("symlinks unavailable: %v", err)
				}
				t.Fatal(err)
			}

			path, err := ActiveFilePath(project, bean)
			if test.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), test.wantErr) || path != "" {
					t.Fatalf("got path %q and error %v, want error containing %q", path, err, test.wantErr)
				}
				if test.name == "archived" && !errors.Is(err, ErrBeanArchived) {
					t.Fatalf("got %v, want ErrBeanArchived", err)
				}
				return
			}
			want, resolveErr := filepath.EvalSymlinks(test.target)
			if resolveErr != nil {
				t.Fatal(resolveErr)
			}
			if err != nil || path != want {
				t.Fatalf("got path %q and error %v, want %q", path, err, want)
			}
		})
	}
}
