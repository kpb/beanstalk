package tui

import (
	"errors"
	"os/exec"
	"strings"
	"testing"

	"github.com/kpb/beanstalk/internal/beans"
)

func TestEditSelectedTask(t *testing.T) {
	for _, view := range []string{"list", "details"} {
		t.Run(view, func(t *testing.T) {
			first := beans.Bean{ID: "project-a", Title: "First"}
			second := beans.Bean{ID: "project-b", Title: "Second"}
			edited := second
			edited.Title = "Edited"
			var selected string
			loadErr := errors.New("invalid front matter")
			model := NewTaskList([]beans.Bean{first, second},
				WithTaskEditor(func(bean beans.Bean) (*exec.Cmd, error) {
					selected = bean.ID
					return &exec.Cmd{}, nil
				}),
				WithTaskLoader(func(bool) ([]beans.Bean, error) {
					if loadErr != nil {
						return nil, loadErr
					}
					return []beans.Bean{edited, first}, nil
				}))
			model = updateTaskList(t, model, key("j"))
			if view == "details" {
				model = updateTaskList(t, model, key("enter"))
			}
			start, handoff := model.Update(key("e"))
			model = start.(TaskList)
			if selected != second.ID || !model.editing || handoff == nil {
				t.Fatalf("editor did not open for %s: selected %s", view, selected)
			}
			model = updateTaskList(t, model, key("k"))
			finished, reload := model.Update(taskEditedMessage{err: errors.New("exit status 1")})
			if reload == nil {
				t.Fatal("editor exit did not request a reload")
			}
			model = updateTaskList(t, finished.(TaskList), reload())
			output := plainText(model.render())
			current := model.rows[model.cursor].bean
			if model.editing || current.ID != second.ID || current.Title != second.Title ||
				!strings.Contains(output, "Reload failed: invalid front matter") || !strings.Contains(output, "Editor failed: exit status 1") {
				t.Fatalf("editor and validation failures should retain the selection and appear together: %q", output)
			}

			loadErr = nil
			start, _ = model.Update(key("e"))
			finished, reload = start.Update(taskEditedMessage{})
			model = updateTaskList(t, finished.(TaskList), reload())
			if model.rows[model.cursor].bean.ID != second.ID || model.rows[model.cursor].bean.Title != "Edited" ||
				model.showDetails != (view == "details") || model.reloadErr != nil || model.actionMessage != "" {
				t.Fatalf("reload did not retain selection and view: %q", model.render())
			}
		})
	}
}

func TestEditReloadBlocksStatusPickerUntilDeletedTaskIsGone(t *testing.T) {
	model := NewTaskList([]beans.Bean{{ID: "project-a", Title: "Task", Status: "todo"}},
		WithTaskEditor(func(beans.Bean) (*exec.Cmd, error) { return &exec.Cmd{}, nil }),
		WithTaskLoader(func(bool) ([]beans.Bean, error) { return nil, nil }),
		WithStatusUpdater(func(string, string) error {
			t.Fatal("status updater called for a deleted task")
			return nil
		}),
	)
	started, _ := model.Update(key("e"))
	reloading, load := started.Update(taskEditedMessage{})
	pending := updateTaskList(t, reloading.(TaskList), key("s"))
	if !pending.editing || pending.showStatus {
		t.Fatal("status picker was not blocked during the post-edit reload")
	}
	next := updateTaskList(t, pending, load())
	next = updateTaskList(t, next, key("s"))
	if next.editing || next.showStatus || !strings.Contains(next.render(), "No beans found.") {
		t.Fatalf("reload did not leave the TUI on the empty task list: %q", next.render())
	}
}

func TestEditUnavailableTask(t *testing.T) {
	for _, test := range []struct {
		path   string
		called bool
		want   string
	}{
		{"archive/project-a.md", false, "Archived tasks are read-only"},
		{"project-a.md", true, "set EDITOR or VISUAL"},
	} {
		called := false
		model := NewTaskList([]beans.Bean{{ID: "project-a", Path: test.path}},
			WithTaskEditor(func(beans.Bean) (*exec.Cmd, error) {
				called = true
				return nil, errors.New("set EDITOR or VISUAL")
			}))
		next, command := model.Update(key("e"))
		model = next.(TaskList)
		if command != nil || called != test.called || !strings.Contains(model.render(), test.want) {
			t.Errorf("%s: editor called = %t, view = %q", test.path, called, model.render())
		}
	}
}
