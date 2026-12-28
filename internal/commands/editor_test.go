package commands

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/kpb/beanstalk/internal/beans"
)

func TestTaskEditorCommand(t *testing.T) {
	project := t.TempDir()
	editor := filepath.Join(project, "my editor.exe")
	task := beans.Bean{ID: "project-a", Path: "project-a--task ; $HOME.md"}
	taskPath := filepath.Join(project, "custom tasks", task.Path)
	if err := os.Mkdir(filepath.Dir(taskPath), 0o755); err != nil {
		t.Fatal(err)
	}
	for path, contents := range map[string]string{
		filepath.Join(project, ".beans.yml"): "beans:\n  path: custom tasks\n",
		editor:                               "",
		taskPath:                             "invalid Markdown front matter",
	} {
		if err := os.WriteFile(path, []byte(contents), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	t.Setenv("EDITOR", "'"+editor+"' --wait '$HOME; literal'")
	t.Setenv("VISUAL", "missing-visual")
	command, err := taskEditorCommand(project, task)
	if err != nil {
		t.Fatal(err)
	}
	resolvedTaskPath, err := filepath.EvalSymlinks(taskPath)
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{editor, "--wait", "$HOME; literal", resolvedTaskPath}; !slices.Equal(command.Args, want) || command.Dir != project {
		t.Fatalf("command args = %q, dir = %q; want %q in %q", command.Args, command.Dir, want, project)
	}

	t.Setenv("EDITOR", " ")
	t.Setenv("VISUAL", "'"+editor+"'")
	command, err = taskEditorCommand(project, task)
	if err != nil || command.Path != editor {
		t.Fatalf("VISUAL fallback: command = %v, err = %v", command, err)
	}

	for _, test := range []struct{ setting, want string }{
		{"", "set EDITOR or VISUAL"},
		{"editor 'unterminated", "invalid EDITOR"},
		{"editor | other", "invalid EDITOR"},
		{"no-such-beanstalk-test-editor", "check EDITOR"},
	} {
		t.Setenv("VISUAL", "")
		t.Setenv("EDITOR", test.setting)
		if _, err := taskEditorCommand(project, task); err == nil || !strings.Contains(err.Error(), test.want) {
			t.Errorf("EDITOR %q: got %v, want %q", test.setting, err, test.want)
		}
	}

	if err := os.Remove(taskPath); err != nil {
		t.Fatal(err)
	}
	if _, err := taskEditorCommand(project, task); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("stale selection: got %v, want missing file", err)
	}
	task.Path = "archive/" + task.Path
	if _, err := taskEditorCommand(project, task); !errors.Is(err, beans.ErrBeanArchived) {
		t.Errorf("archived selection: got %v, want read-only", err)
	}
}
