package tui

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/kpb/beanstalk/internal/beans"
	"github.com/kpb/beanstalk/internal/releases"
)

func TestTaskListReleaseNotice(t *testing.T) {
	model := NewTaskList(testBeans(), WithReleaseCheck(func() string { return "v0.10.0" }))
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 100, Height: 12})
	model = updateTaskList(t, model, model.Init()())
	content := model.View().Content
	if !strings.Contains(content, "New Beanstalk v0.10.0") || !strings.Contains(content, releases.UpgradeURL) {
		t.Fatalf("release notice missing version or upgrade link:\n%s", content)
	}
	if lines := strings.Count(content, "\n"); lines != 12 {
		t.Errorf("view uses %d lines, want 12", lines)
	}
	model = updateTaskList(t, model, key("x"))
	if content := model.View().Content; strings.Contains(content, releases.UpgradeURL) {
		t.Errorf("dismissed notice still visible:\n%s", content)
	}
}

func TestTaskListNavigationAndBounds(t *testing.T) {
	model := NewTaskList(testBeans())
	model = updateTaskList(t, model, key("down"))
	model = updateTaskList(t, model, key("j"))
	model = updateTaskList(t, model, key("down"))
	if model.cursor != 2 {
		t.Errorf("cursor = %d, want 2", model.cursor)
	}

	model = updateTaskList(t, model, key("g"))
	if model.cursor != 0 {
		t.Errorf("cursor after g = %d, want 0", model.cursor)
	}
	model = updateTaskList(t, model, key("end"))
	if model.cursor != 2 {
		t.Errorf("cursor after end = %d, want 2", model.cursor)
	}
	model = updateTaskList(t, model, key("up"))
	model = updateTaskList(t, model, key("k"))
	model = updateTaskList(t, model, key("up"))
	if model.cursor != 0 {
		t.Errorf("cursor = %d, want 0", model.cursor)
	}
}

func TestTaskListInitStartsRefreshWhenLoaderIsConfigured(t *testing.T) {
	if command := NewTaskList(testBeans()).Init(); command != nil {
		t.Error("refresh command is configured without a loader")
	}
	model := NewTaskList(testBeans(), WithTaskLoader(func(bool) ([]beans.Bean, error) {
		return nil, nil
	}))
	if command := model.Init(); command == nil {
		t.Error("refresh command is nil with a loader")
	}
}

func TestTaskListScrollsAndRenders(t *testing.T) {
	model := NewTaskList(testBeans())
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 54, Height: 7})
	model = updateTaskList(t, model, key("down"))
	model = updateTaskList(t, model, key("down"))
	if model.cursor != 2 || model.offset != 1 {
		t.Errorf("model = %#v, want cursor 2 and offset 1", model)
	}

	view := model.View()
	content := unstyled(view.Content)
	for _, want := range []string{"Beanstalk tasks (3)", "> project-c", "q quit"} {
		if !strings.Contains(content, want) {
			t.Errorf("view does not contain %q:\n%s", want, view.Content)
		}
	}
	if !view.AltScreen || view.WindowTitle != "Beanstalk" {
		t.Errorf("view settings = %#v", view)
	}
}

func TestTaskListBoundsInitialAndShortTerminalViews(t *testing.T) {
	loaded := append(testBeans(),
		beans.Bean{ID: "project-d", Title: "Fourth", Status: "todo", Priority: "normal", Type: "task"},
		beans.Bean{ID: "project-e", Title: "Fifth", Status: "todo", Priority: "normal", Type: "task"},
		beans.Bean{ID: "project-f", Title: "Sixth", Status: "todo", Priority: "normal", Type: "task"},
	)
	model := NewTaskList(loaded)
	if got, want := model.visibleRows(), defaultVisibleRows; got != want {
		t.Errorf("initial visible rows = %d, want %d", got, want)
	}

	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 80, Height: fixedLines})
	if got := model.visibleRows(); got != 1 {
		t.Errorf("short-terminal visible rows = %d, want 1", got)
	}
	view := unstyled(model.View().Content)
	if !strings.Contains(view, "> project-a") || strings.Contains(view, "project-b") {
		t.Errorf("short-terminal view = %q", view)
	}
	if got := strings.Count(strings.TrimSuffix(view, "\n"), "\n") + 1; got > fixedLines {
		t.Errorf("short-terminal lines = %d, height = %d", got, fixedLines)
	}
}

func TestTaskListRendersSplitDetailPaneAndHelp(t *testing.T) {
	loaded := testBeans()
	loaded[0].Body = "Selected task body"
	model := NewTaskList(loaded,
		WithTaskClaimer(func(string) error { return nil }),
		WithStatusUpdater(func(string, string) error { return nil }),
	)
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
	view := unstyled(model.View().Content)
	for _, want := range []string{"Tasks (3)", "project-a", "Selected task body", "╭", "╰", "│", "j/k navigate", "q quit"} {
		if !strings.Contains(view, want) {
			t.Errorf("split view does not contain %q:\n%s", want, view)
		}
	}

	model = updateTaskList(t, model, key("?"))
	for _, want := range []string{"Keyboard Shortcuts", "tab or enter", "claim selected todo task", "change selected task status", "q or ctrl+c", "? or esc"} {
		if view := unstyled(model.View().Content); !strings.Contains(view, want) {
			t.Errorf("help view does not contain %q:\n%s", want, view)
		}
	}
}

func TestTaskListCentersBorderedHelpOverDimmedBackground(t *testing.T) {
	model := NewTaskList(testBeans())
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
	model = updateTaskList(t, model, key("?"))
	view := model.View().Content
	if !strings.Contains(view, ansiDim+ansiGray+"╭ Tasks (3)") {
		t.Errorf("help background is not dimmed:\n%s", view)
	}
	if !strings.Contains(view, ansiMagenta+"╭") {
		t.Errorf("help modal top border is not styled:\n%s", view)
	}

	lines := strings.Split(strings.TrimSuffix(unstyled(view), "\n"), "\n")
	if got, want := len(lines), 18; got != want {
		t.Fatalf("help view lines = %d, want %d:\n%s", got, want, view)
	}
	if !strings.Contains(strings.Join(lines, "\n"), "│  Keyboard Shortcuts") {
		t.Errorf("help modal title is not padded:\n%s", view)
	}
	for _, line := range lines {
		if got := displayWidth(line); got > splitPaneWidth {
			t.Errorf("help view line width = %d, want at most %d: %q", got, splitPaneWidth, line)
		}
		if start := strings.Index(line, "Keyboard Shortcuts"); start >= 0 {
			if got, want := displayWidth(line[:start]), 17; got != want {
				t.Errorf("help modal left offset = %d, want %d: %q", got, want, line)
			}
		}
	}
}

func TestTaskListSeparatesCloseHelpInstruction(t *testing.T) {
	lines := NewTaskList(testBeans()).helpLines()
	if got := plainText(lines[len(lines)-1]); !strings.HasPrefix(got, "? or esc") || !strings.HasSuffix(got, "close help") {
		t.Errorf("final help line = %q, want close help instruction", got)
	}
	if got := lines[len(lines)-2]; got != "" {
		t.Errorf("line before close help = %q, want blank", got)
	}
}

func TestTaskListAlignsHelpDescriptionsWhenSpaceAllows(t *testing.T) {
	model := NewTaskList(testBeans(), WithTaskClaimer(func(string) error { return nil }))
	model.width = splitPaneWidth
	for _, description := range []string{"move selection", "collapse, expand", "claim selected", "close help"} {
		for _, line := range model.helpLines() {
			if position := strings.Index(plainText(line), description); position >= 0 {
				if got, want := position, 18; got != want {
					t.Errorf("description %q starts at %d, want %d: %q", description, got, want, plainText(line))
				}
				break
			}
		}
	}
}

func TestTaskListKeepsHelpDescriptionsCompactOnNarrowTerminals(t *testing.T) {
	model := NewTaskList(testBeans())
	model.width = 40
	for _, line := range model.helpLines() {
		if line := plainText(line); strings.Contains(line, "move selection") {
			if got, want := strings.Index(line, "move selection"), len("j/k or up/down "); got != want {
				t.Errorf("narrow description starts at %d, want %d: %q", got, want, line)
			}
			return
		}
	}
	t.Error("move selection help line not found")
}

func TestTaskListBoundsHelpModalOnNarrowTerminals(t *testing.T) {
	model := NewTaskList(testBeans())
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 40, Height: 10})
	model = updateTaskList(t, model, key("?"))
	lines := strings.Split(strings.TrimSuffix(unstyled(model.View().Content), "\n"), "\n")
	if got, want := len(lines), 10; got != want {
		t.Fatalf("help view lines = %d, want %d", got, want)
	}
	for _, line := range lines {
		if got := displayWidth(line); got > 40 {
			t.Errorf("help view line width = %d, want at most 40: %q", got, line)
		}
	}
	if !strings.Contains(strings.Join(lines, "\n"), "? or esc close help") {
		t.Errorf("narrow help view does not retain close instruction:\n%s", model.View().Content)
	}
}

func TestTaskListClosesHelpWithEscape(t *testing.T) {
	model := NewTaskList(testBeans())
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
	model = updateTaskList(t, model, key("?"))
	model = updateTaskList(t, model, key("esc"))
	if view := unstyled(model.View().Content); strings.Contains(view, "Keyboard Shortcuts") || !strings.Contains(view, "Tasks (3)") {
		t.Errorf("view after closing help with escape = %q", view)
	}
}

func TestTaskListTogglesFullScreenDetailAtAnyWidth(t *testing.T) {
	loaded := testBeans()
	loaded[0].Body = "Selected task body"
	for _, width := range []int{splitPaneWidth - 1, splitPaneWidth} {
		t.Run(fmt.Sprintf("width %d", width), func(t *testing.T) {
			model := NewTaskList(loaded)
			model = updateTaskList(t, model, tea.WindowSizeMsg{Width: width, Height: 18})
			model = updateTaskList(t, model, key("tab"))
			if view := unstyled(model.View().Content); !strings.Contains(view, "Task details") || !strings.Contains(view, "Selected task body") || !strings.Contains(view, "tab/enter/esc back") {
				t.Errorf("full-screen detail view = %q", view)
			}
			model = updateTaskList(t, model, key("enter"))
			if view := model.View().Content; strings.Contains(view, "Task details") {
				t.Errorf("list view after return = %q", view)
			}
		})
	}
}

func TestTaskListFullScreenDetailClosesWithEscape(t *testing.T) {
	model := NewTaskList(testBeans())
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
	model = updateTaskList(t, model, key("enter"))
	model = updateTaskList(t, model, key("esc"))
	if view := model.View().Content; strings.Contains(view, "Task details") || !strings.Contains(view, "Tasks (3)") {
		t.Errorf("split view after escape = %q", view)
	}
}

func TestTaskListFullScreenDetailShowsAvailableActions(t *testing.T) {
	model := NewTaskList(testBeans(),
		WithTaskLoader(func(bool) ([]beans.Bean, error) { return nil, nil }),
		WithTaskClaimer(func(string) error { return nil }),
		WithStatusUpdater(func(string, string) error { return nil }),
	)
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 160, Height: 18})
	model = updateTaskList(t, model, key("enter"))
	view := unstyled(model.View().Content)
	for _, want := range []string{"s status", "c claim", "r reload"} {
		if !strings.Contains(view, want) {
			t.Errorf("full-screen detail footer does not contain %q:\n%s", want, view)
		}
	}
	if strings.Contains(view, "a show archived") {
		t.Errorf("full-screen detail footer shows archive toggle:\n%s", view)
	}
}

func TestTaskListFullScreenDetailScrollsWithoutChangingSelection(t *testing.T) {
	loaded := testBeans()
	loaded[0].Body = strings.Join([]string{
		"Body line 1", "Body line 2", "Body line 3", "Body line 4", "Body line 5", "Body line 6", "Body line 7", "Body line 8", "Body line 9", "Body line 10",
	}, "\n")
	model := NewTaskList(loaded)
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 80, Height: 14})
	model = updateTaskList(t, model, key("enter"))
	model = updateTaskList(t, model, key("down"))
	model = updateTaskList(t, model, key("j"))
	if model.rows[model.cursor].bean.ID != "project-a" || model.detailOffset != 2 {
		t.Errorf("model after detail scrolling = %#v", model)
	}
	model = updateTaskList(t, model, key("end"))
	if view := model.View().Content; !strings.Contains(view, "Body line 10") || model.rows[model.cursor].bean.ID != "project-a" {
		t.Errorf("detail view at end = %q", view)
	}
	model = updateTaskList(t, model, key("home"))
	if model.detailOffset != 0 {
		t.Errorf("detail offset after home = %d, want 0", model.detailOffset)
	}
}

func TestTaskListFullScreenDetailRetainsHelpAndStatusInteractions(t *testing.T) {
	model := NewTaskList(testBeans(), WithStatusUpdater(func(string, string) error { return nil }))
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
	model = updateTaskList(t, model, key("enter"))
	model = updateTaskList(t, model, key("?"))
	if view := unstyled(model.View().Content); !strings.Contains(view, "Keyboard Shortcuts") {
		t.Errorf("help view from full-screen details = %q", view)
	}
	model = updateTaskList(t, model, key("?"))
	model = updateTaskList(t, model, key("s"))
	if view := model.View().Content; !strings.Contains(view, "Change task status") {
		t.Errorf("status picker from full-screen details = %q", view)
	}
	model = updateTaskList(t, model, key("esc"))
	if view := model.View().Content; !strings.Contains(view, "Task details") {
		t.Errorf("full-screen details after closing status picker = %q", view)
	}
}

func TestTaskListKeepsCompactViewOnShortTerminals(t *testing.T) {
	model := NewTaskList(testBeans())
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 40, Height: fixedLines})
	model = updateTaskList(t, model, key("enter"))
	if view := model.View().Content; strings.Contains(view, "Task details") || !strings.Contains(view, "Beanstalk tasks") {
		t.Errorf("compact view after opening details = %q", view)
	}
}

func TestTaskListShowsMutationFeedbackInNarrowDetailView(t *testing.T) {
	reloadError := errors.New("disk unavailable")
	model := NewTaskList(testBeans(),
		WithTaskClaimer(func(string) error { return nil }),
		WithTaskLoader(func(bool) ([]beans.Bean, error) { return nil, reloadError }),
	)
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth - 1, Height: 18})
	model = updateTaskList(t, model, key("tab"))
	updated, command := model.Update(key("c"))
	if command == nil {
		t.Fatal("claim command is nil")
	}
	updated, command = updated.(TaskList).Update(command())
	if command == nil {
		t.Fatal("reload command is nil")
	}
	model = updateTaskList(t, updated.(TaskList), command())
	for _, want := range []string{"Claimed project-a", "Reload failed: disk unavailable"} {
		if view := model.View().Content; !strings.Contains(view, want) {
			t.Errorf("detail view does not contain %q:\n%s", want, view)
		}
	}
}

func TestTaskListChangesStatusAndReloadsPreservingSelection(t *testing.T) {
	updatedStatus := ""
	model := NewTaskList(testBeans(),
		WithStatusUpdater(func(id, status string) error {
			if id != "project-b" {
				t.Errorf("updated ID = %q, want project-b", id)
			}
			updatedStatus = status
			return nil
		}),
		WithTaskLoader(func(bool) ([]beans.Bean, error) {
			loaded := testBeans()
			loaded[1].Status = updatedStatus
			return loaded, nil
		}),
	)
	model = updateTaskList(t, model, key("down"))
	model = updateTaskList(t, model, key("s"))
	if view := model.View().Content; !strings.Contains(view, "Change task status") || !strings.Contains(view, "> todo") {
		t.Errorf("status picker view = %q", view)
	}
	model = updateTaskList(t, model, key("down"))
	updated, command := model.Update(key("enter"))
	if command == nil {
		t.Fatal("status update command is nil")
	}
	list := updated.(TaskList)
	updated, command = list.Update(command())
	if command == nil {
		t.Fatal("reload command is nil")
	}
	model = updateTaskList(t, updated.(TaskList), command())
	if updatedStatus != "in-progress" {
		t.Errorf("updated status = %q, want in-progress", updatedStatus)
	}
	if model.showStatus || model.rows[model.cursor].bean.ID != "project-b" || model.rows[model.cursor].bean.Status != "in-progress" {
		t.Errorf("model after status update = %#v", model)
	}
}

func TestTaskListPreservesDraftStatusInPicker(t *testing.T) {
	updatedStatus := ""
	model := NewTaskList([]beans.Bean{{ID: "project-draft", Title: "Draft", Status: "draft", Priority: "normal", Type: "task"}},
		WithStatusUpdater(func(id, status string) error {
			if id != "project-draft" {
				t.Errorf("updated ID = %q, want project-draft", id)
			}
			updatedStatus = status
			return nil
		}),
	)

	model = updateTaskList(t, model, key("s"))
	if view := model.View().Content; !strings.Contains(view, "> draft") {
		t.Errorf("status picker view = %q", view)
	}
	updated, command := model.Update(key("enter"))
	if command == nil {
		t.Fatal("status update command is nil")
	}
	updated.(TaskList).Update(command())
	if updatedStatus != "draft" {
		t.Errorf("updated status = %q, want draft", updatedStatus)
	}
}

func TestTaskListClaimsTodoTaskAndReloadsPreservingSelection(t *testing.T) {
	claimedID := ""
	model := NewTaskList(testBeans(),
		WithTaskClaimer(func(id string) error {
			claimedID = id
			return nil
		}),
		WithTaskLoader(func(bool) ([]beans.Bean, error) {
			loaded := testBeans()
			loaded[1].Status = "in-progress"
			return loaded, nil
		}),
	)
	model = updateTaskList(t, model, key("down"))
	updated, command := model.Update(key("c"))
	if command == nil {
		t.Fatal("claim command is nil")
	}
	updated, command = updated.(TaskList).Update(command())
	if command == nil {
		t.Fatal("reload command is nil")
	}
	model = updateTaskList(t, updated.(TaskList), command())
	if claimedID != "project-b" {
		t.Errorf("claimed ID = %q, want project-b", claimedID)
	}
	if model.rows[model.cursor].bean.ID != "project-b" || model.rows[model.cursor].bean.Status != "in-progress" {
		t.Errorf("model after claim = %#v", model)
	}
	if view := model.View().Content; !strings.Contains(view, "Claimed project-b") {
		t.Errorf("claim success view = %q", view)
	}
}

func TestTaskListHandlesClaimFailuresWithoutQuitting(t *testing.T) {
	model := NewTaskList(testBeans(), WithTaskClaimer(func(string) error {
		return beans.ErrBeanNotClaimable
	}))
	updated, command := model.Update(key("c"))
	if command == nil {
		t.Fatal("claim command is nil")
	}
	model = updateTaskList(t, updated.(TaskList), command())
	if view := model.View().Content; !strings.Contains(view, "Claim failed: bean is not available to claim") {
		t.Errorf("claim failure view = %q", view)
	}
}

func TestTaskListOnlyClaimsTodoTasks(t *testing.T) {
	claims := 0
	loaded := testBeans()
	loaded[0].Status = "in-progress"
	model := NewTaskList(loaded, WithTaskClaimer(func(string) error {
		claims++
		return nil
	}))
	updated, command := model.Update(key("c"))
	if command != nil {
		t.Fatal("claim command is not nil for an in-progress task")
	}
	model = updated.(TaskList)
	if claims != 0 || !strings.Contains(model.View().Content, "Only todo tasks can be claimed") {
		t.Errorf("model after in-progress claim = %#v, claims = %d", model, claims)
	}
}

func TestTaskListKeepsStatusPickerOpenAfterUpdateFailure(t *testing.T) {
	updateError := errors.New("disk unavailable")
	model := NewTaskList(testBeans(), WithStatusUpdater(func(string, string) error {
		return updateError
	}))
	model = updateTaskList(t, model, key("s"))
	updated, command := model.Update(key("enter"))
	if command == nil {
		t.Fatal("status update command is nil")
	}
	model = updateTaskList(t, updated.(TaskList), command())
	if !model.showStatus || !errors.Is(model.statusErr, updateError) {
		t.Errorf("model after status update failure = %#v", model)
	}
	if view := model.View().Content; !strings.Contains(view, "Update failed: disk unavailable") {
		t.Errorf("status failure view = %q", view)
	}
}

func TestTaskListReportsReloadFailuresAfterMutations(t *testing.T) {
	reloadError := errors.New("disk unavailable")

	t.Run("status update", func(t *testing.T) {
		model := NewTaskList(testBeans(),
			WithStatusUpdater(func(string, string) error { return nil }),
			WithTaskLoader(func(bool) ([]beans.Bean, error) { return nil, reloadError }),
		)
		model = updateTaskList(t, model, key("s"))
		updated, command := model.Update(key("enter"))
		if command == nil {
			t.Fatal("status update command is nil")
		}
		updated, command = updated.(TaskList).Update(command())
		if command == nil {
			t.Fatal("reload command is nil")
		}
		model = updateTaskList(t, updated.(TaskList), command())
		if model.showStatus || !errors.Is(model.reloadErr, reloadError) {
			t.Errorf("model after reload failure = %#v", model)
		}
		if view := model.View().Content; !strings.Contains(view, "Reload failed: disk unavailable") {
			t.Errorf("reload failure view = %q", view)
		}
	})

	t.Run("claim", func(t *testing.T) {
		model := NewTaskList(testBeans(),
			WithTaskClaimer(func(string) error { return nil }),
			WithTaskLoader(func(bool) ([]beans.Bean, error) { return nil, reloadError }),
		)
		updated, command := model.Update(key("c"))
		if command == nil {
			t.Fatal("claim command is nil")
		}
		updated, command = updated.(TaskList).Update(command())
		if command == nil {
			t.Fatal("reload command is nil")
		}
		model = updateTaskList(t, updated.(TaskList), command())
		if !errors.Is(model.reloadErr, reloadError) || model.actionMessage != "Claimed project-a" {
			t.Errorf("model after reload failure = %#v", model)
		}
		if view := model.View().Content; !strings.Contains(view, "Reload failed: disk unavailable") {
			t.Errorf("reload failure view = %q", view)
		}
	})
}

func TestTaskListRendersStatusPickerOnShortTerminals(t *testing.T) {
	model := NewTaskList(testBeans(), WithStatusUpdater(func(string, string) error {
		return nil
	}))
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 40, Height: fixedLines})
	model = updateTaskList(t, model, key("s"))
	if view := model.View().Content; !strings.Contains(view, "Change status") || !strings.Contains(view, "> todo") {
		t.Errorf("compact status picker view = %q", view)
	}
	model = updateTaskList(t, model, key("down"))
	if view := model.View().Content; !strings.Contains(view, "> in-progress") {
		t.Errorf("compact status picker after selection = %q", view)
	}
}

func TestTaskListStylesShortcutHintsInEveryView(t *testing.T) {
	withActions := func() TaskList {
		return NewTaskList(testBeans(),
			WithTaskClaimer(func(string) error { return nil }),
			WithStatusUpdater(func(string, string) error { return nil }),
		)
	}

	tests := []struct {
		name string
		view func() string
		want string
	}{
		{
			name: "list footer",
			view: func() string {
				model := withActions()
				model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 80, Height: 12})
				return model.View().Content
			},
			want: shortcut("j/k", "navigate"),
		},
		{
			name: "split footer",
			view: func() string {
				model := withActions()
				model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
				return model.View().Content
			},
			want: shortcut("j/k", "navigate"),
		},
		{
			name: "detail footer",
			view: func() string {
				model := withActions()
				model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 80, Height: 18})
				model = updateTaskList(t, model, key("enter"))
				return model.View().Content
			},
			want: shortcut("j/k", "scroll"),
		},
		{
			name: "help modal",
			view: func() string {
				model := withActions()
				model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
				model = updateTaskList(t, model, key("?"))
				return model.View().Content
			},
			want: shortcut("h/l or left/right", "collapse, expand, parent, child"),
		},
		{
			name: "status picker",
			view: func() string {
				model := withActions()
				model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 80, Height: 18})
				model = updateTaskList(t, model, key("s"))
				return model.View().Content
			},
			want: shortcut("j/k", "select"),
		},
		{
			name: "compact footer",
			view: func() string {
				model := withActions()
				model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 40, Height: fixedLines})
				return model.View().Content
			},
			want: shortcut("q", "quit"),
		},
		{
			name: "compact status picker",
			view: func() string {
				model := withActions()
				model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 40, Height: fixedLines})
				model = updateTaskList(t, model, key("s"))
				return model.View().Content
			},
			want: shortcut("j/k", "select"),
		},
		{
			name: "empty list",
			view: func() string {
				return NewTaskList(nil).View().Content
			},
			want: shortcut("q", "quit"),
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if view := test.view(); !strings.Contains(view, test.want) {
				t.Errorf("view does not contain styled shortcut %q:\n%s", test.want, view)
			}
		})
	}
}

func TestTaskListReservesSpaceForClaimFeedback(t *testing.T) {
	loaded := append(testBeans(),
		beans.Bean{ID: "project-d", Title: "Fourth"},
		beans.Bean{ID: "project-e", Title: "Fifth"},
		beans.Bean{ID: "project-f", Title: "Sixth"},
	)
	model := NewTaskList(loaded, WithTaskClaimer(func(string) error { return nil }))
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 200, Height: 8})
	model.actionMessage = "Claimed project-a"
	if view := unstyled(model.View().Content); !strings.Contains(view, "Claimed project-a") || !strings.Contains(view, "q quit") {
		t.Errorf("split view with claim feedback = %q", view)
	}

	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 40, Height: 3})
	if view := unstyled(model.View().Content); !strings.Contains(view, "Claimed project-a") || !strings.Contains(view, "q quit") {
		t.Errorf("compact view with claim feedback = %q", view)
	}
}

func TestTaskListHandlesEmptyAndQuit(t *testing.T) {
	model := NewTaskList(nil)
	model = updateTaskList(t, model, key("down"))
	if model.cursor != 0 || model.offset != 0 {
		t.Errorf("empty model = %#v", model)
	}
	if got := model.View().Content; !strings.Contains(got, "No beans found.") {
		t.Errorf("empty view = %q", got)
	}

	updated, command := model.Update(key("q"))
	if command == nil {
		t.Fatal("quit command is nil")
	}
	message := command()
	if _, ok := message.(tea.QuitMsg); !ok {
		t.Errorf("quit message = %T, want tea.QuitMsg", message)
	}
	if _, ok := updated.(TaskList); !ok {
		t.Errorf("updated model = %T, want TaskList", updated)
	}
	_, command = model.Update(tea.KeyPressMsg(tea.Key{Code: 'c', Mod: tea.ModCtrl}))
	if command == nil {
		t.Fatal("ctrl-c quit command is nil")
	}
}

func TestFlattenTaskTreeOrdersHierarchyAndOrphansStably(t *testing.T) {
	loaded := []beans.Bean{
		{ID: "root-a", Title: "Root A"},
		{ID: "child-a", Title: "Child A", Parent: "root-a"},
		{ID: "grandchild", Title: "Grandchild", Parent: "child-a"},
		{ID: "orphan", Title: "Orphan", Parent: "missing"},
		{ID: "root-b", Title: "Root B"},
		{ID: "child-b", Title: "Child B", Parent: "root-b"},
	}

	rows, children := flattenTaskTree(loaded, nil)
	if got, want := rowIDs(rows), []string{"root-a", "child-a", "grandchild", "orphan", "root-b", "child-b"}; !equalStringSlices(got, want) {
		t.Errorf("row IDs = %v, want %v", got, want)
	}
	if got, want := rowDepths(rows), []int{0, 1, 2, 0, 0, 1}; !equalIntSlices(got, want) {
		t.Errorf("row depths = %v, want %v", got, want)
	}
	if !children["root-a"] || !children["child-a"] || !children["root-b"] || children["orphan"] {
		t.Errorf("children = %v", children)
	}
}

func TestFlattenTaskTreeHandlesCyclesWithoutDroppingRows(t *testing.T) {
	loaded := []beans.Bean{
		{ID: "root", Title: "Root"},
		{ID: "cycle-a", Title: "Cycle A", Parent: "cycle-b"},
		{ID: "cycle-b", Title: "Cycle B", Parent: "cycle-a"},
	}

	rows, _ := flattenTaskTree(loaded, nil)
	if got, want := rowIDs(rows), []string{"root", "cycle-a", "cycle-b"}; !equalStringSlices(got, want) {
		t.Errorf("row IDs = %v, want %v", got, want)
	}
	if got, want := rowDepths(rows), []int{0, 0, 1}; !equalIntSlices(got, want) {
		t.Errorf("row depths = %v, want %v", got, want)
	}
}

func TestTaskListCollapseUpdatesRowsAndClampsSelection(t *testing.T) {
	model := NewTaskList([]beans.Bean{
		{ID: "root", Title: "Root"},
		{ID: "child", Title: "Child", Parent: "root"},
		{ID: "grandchild", Title: "Grandchild", Parent: "child"},
		{ID: "other", Title: "Other"},
	})
	model.cursor = 3
	model.collapsed["root"] = true
	model.rebuildRows()
	if got, want := rowIDs(model.rows), []string{"root", "other"}; !equalStringSlices(got, want) {
		t.Errorf("visible row IDs = %v, want %v", got, want)
	}
	if model.cursor != 1 || model.offset != 0 {
		t.Errorf("model after collapse = %#v, want cursor 1 and offset 0", model)
	}

	model.cursor = 0
	model.toggleCurrent()
	if got, want := rowIDs(model.rows), []string{"root", "child", "grandchild", "other"}; !equalStringSlices(got, want) {
		t.Errorf("visible row IDs after expand = %v, want %v", got, want)
	}
}

func TestTaskListRendersAndNavigatesHierarchy(t *testing.T) {
	model := NewTaskList(testBeans())
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: 120, Height: 10})
	if view := plainText(model.View().Content); !strings.Contains(view, "First") || !strings.Contains(view, "└─project-b T T Second") {
		t.Errorf("hierarchy view = %q", view)
	}

	model = updateTaskList(t, model, key("right"))
	if model.rows[model.cursor].bean.ID != "project-b" {
		t.Errorf("selected bean after right = %q, want project-b", model.rows[model.cursor].bean.ID)
	}
	model = updateTaskList(t, model, key("left"))
	if model.rows[model.cursor].bean.ID != "project-a" {
		t.Errorf("selected bean after left = %q, want project-a", model.rows[model.cursor].bean.ID)
	}

	model = updateTaskList(t, model, key("h"))
	if got, want := rowIDs(model.rows), []string{"project-a", "project-c"}; !equalStringSlices(got, want) {
		t.Errorf("visible row IDs after collapse = %v, want %v", got, want)
	}
	if view := plainText(model.View().Content); !strings.Contains(view, "+ project-a T T First") {
		t.Errorf("collapsed hierarchy view = %q", view)
	}

	model = updateTaskList(t, model, key("l"))
	if got, want := rowIDs(model.rows), []string{"project-a", "project-b", "project-c"}; !equalStringSlices(got, want) {
		t.Errorf("visible row IDs after expand = %v, want %v", got, want)
	}
}

func TestTaskListNavigatesNestedHierarchy(t *testing.T) {
	model := NewTaskList([]beans.Bean{
		{ID: "root", Title: "Root"},
		{ID: "child", Title: "Child", Parent: "root"},
		{ID: "grandchild", Title: "Grandchild", Parent: "child"},
		{ID: "sibling", Title: "Sibling", Parent: "root"},
	})

	model = updateTaskList(t, model, key("right"))
	if selected := model.rows[model.cursor].bean.ID; selected != "child" {
		t.Errorf("selected bean after right = %q, want child", selected)
	}
	model = updateTaskList(t, model, key("right"))
	if selected := model.rows[model.cursor].bean.ID; selected != "grandchild" {
		t.Errorf("selected bean after nested right = %q, want grandchild", selected)
	}
	model = updateTaskList(t, model, key("left"))
	if selected := model.rows[model.cursor].bean.ID; selected != "child" {
		t.Errorf("selected bean after left = %q, want child", selected)
	}
	model = updateTaskList(t, model, key("left"))
	if got, want := rowIDs(model.rows), []string{"root", "child", "sibling"}; !equalStringSlices(got, want) {
		t.Errorf("visible row IDs after collapsing child = %v, want %v", got, want)
	}
	model = updateTaskList(t, model, key("right"))
	if got, want := rowIDs(model.rows), []string{"root", "child", "grandchild", "sibling"}; !equalStringSlices(got, want) {
		t.Errorf("visible row IDs after expanding child = %v, want %v", got, want)
	}
}

func TestTreeTitleDrawsBranchesAndContinuationGuides(t *testing.T) {
	loaded := []beans.Bean{
		{ID: "root", Title: "Root"},
		{ID: "first", Title: "First", Parent: "root"},
		{ID: "grandchild", Title: "Grandchild", Parent: "first"},
		{ID: "last", Title: "Last", Parent: "root"},
	}
	rows, children := flattenTaskTree(loaded, nil)
	got := make([]string, len(rows))
	for index, row := range rows {
		got[index] = treeTitle(row, children, nil)
	}
	want := []string{"Root", "├─First", "│  └─Grandchild", "└─Last"}
	if !equalStringSlices(got, want) {
		t.Errorf("tree titles = %q, want %q", got, want)
	}
}

func TestSplitTaskRowsShowIDTypeStatusBeforeHierarchicalTitle(t *testing.T) {
	row := taskRow{bean: beans.Bean{ID: "project-a", Title: "First", Status: "todo", Type: "bug"}}
	view := splitTaskRowView(row, nil, nil, true, 40, splitTaskIDWidth([]taskRow{row}, nil, nil, 40))
	for _, want := range []string{"> project-a B ", ansiYellow + "T" + ansiReset, " First"} {
		if !strings.Contains(view, want) {
			t.Errorf("split task row does not contain %q: %q", want, view)
		}
	}
	if plain := plainText(view); !strings.HasPrefix(plain, "> project-a B T First") {
		t.Errorf("split task row columns are out of order: %q", plain)
	}
	if got := displayWidth(view); got != 40 {
		t.Errorf("split row width = %d, want 40: %q", got, view)
	}
}

func TestSplitTaskRowStylesStatusCellSeparately(t *testing.T) {
	row := taskRow{bean: beans.Bean{ID: "todo-id", Title: "todo title", Status: "todo", Type: "task"}}
	for _, selected := range []bool{false, true} {
		view := splitTaskRowView(row, nil, nil, selected, 40, splitTaskIDWidth([]taskRow{row}, nil, nil, 40))
		if strings.Contains(view, ansiYellow+"todo-id") || strings.Contains(view, ansiYellow+"todo title") {
			t.Errorf("split row styles ID or title as status: %q", view)
		}
		if !strings.Contains(view, ansiYellow+"T"+ansiReset) {
			t.Errorf("split row does not style status cell: %q", view)
		}
	}
}

func TestSplitTaskRowUsesDistinctCompactStatuses(t *testing.T) {
	for status, label := range map[string]string{
		"draft": "D", "todo": "T", "in-progress": "I", "completed": "C", "scrapped": "S",
	} {
		row := taskRow{bean: beans.Bean{ID: "project-a", Title: "First", Status: status, Type: "task"}}
		view := splitTaskRowView(row, nil, nil, false, 40, splitTaskIDWidth([]taskRow{row}, nil, nil, 40))
		if !strings.Contains(view, statusStyle(status)+label+ansiReset) || !strings.HasPrefix(plainText(view), "  project-a T "+label+" First") {
			t.Errorf("status %q row does not show styled %q before title: %q", status, label, view)
		}
	}
}

func TestSplitTaskRowsAlignMetadataAtMinimumAndWidePaneWidths(t *testing.T) {
	loaded := []beans.Bean{
		{ID: "project-a", Title: "Root", Status: "draft", Type: "milestone"},
		{ID: "project-longer", Title: "Child with a long title", Status: "in-progress", Type: "bug", Parent: "project-a"},
		{ID: "project-c", Title: "Last", Status: "completed", Type: "feature"},
	}
	for _, terminalWidth := range []int{splitPaneWidth, 160} {
		t.Run(fmt.Sprintf("width %d", terminalWidth), func(t *testing.T) {
			model := NewTaskList(loaded)
			model = updateTaskList(t, model, tea.WindowSizeMsg{Width: terminalWidth, Height: 18})
			paneWidth := (terminalWidth-1)*3/5 - 2
			lines := model.treePane(paneWidth, 3)
			idColumns := make([]int, 0, len(loaded))
			typeColumns := make([]int, 0, len(loaded))
			statusColumns := make([]int, 0, len(loaded))
			titleColumns := make([]int, 0, len(loaded))
			for index, line := range lines {
				plain := plainText(line)
				if got := displayWidth(line); got != paneWidth {
					t.Errorf("row %d width = %d, want %d: %q", index, got, paneWidth, line)
				}
				idColumns = append(idColumns, displayWidth(plain[:strings.Index(plain, loaded[index].ID)]))
				typeIndex := strings.LastIndex(plain, " "+typeIndicator(loaded[index].Type)+" ")
				typeColumns = append(typeColumns, displayWidth(plain[:typeIndex])+1)
				statusColumn := typeColumns[index] + 2 // Type and the following space.
				statusColumns = append(statusColumns, statusColumn)
				if plain[typeIndex+3:typeIndex+4] != statusIndicator(loaded[index].Status) {
					t.Errorf("row %d status is not at column %d: %q", index, statusColumn, plain)
				}
				titleColumns = append(titleColumns, displayWidth(plain[:strings.Index(plain, loaded[index].Title)]))
			}
			for index := 1; index < len(loaded); index++ {
				if typeColumns[index] != typeColumns[0] || statusColumns[index] != statusColumns[0] || titleColumns[index] != titleColumns[0] {
					t.Errorf("row %d columns = %d/%d/%d, want %d/%d/%d: %q", index, typeColumns[index], statusColumns[index], titleColumns[index], typeColumns[0], statusColumns[0], titleColumns[0], lines[index])
				}
			}
			if !(idColumns[0] < typeColumns[0] && typeColumns[0] < statusColumns[0] && statusColumns[0] < titleColumns[0]) {
				t.Errorf("columns are out of order: ID/type/status/title = %d/%d/%d/%d", idColumns[0], typeColumns[0], statusColumns[0], titleColumns[0])
			}
			if !strings.Contains(plainText(lines[1]), "└─"+loaded[1].ID) || idColumns[1] <= idColumns[0] {
				t.Errorf("child ID loses hierarchy: %q", lines[1])
			}
			child := plainText(lines[1])
			if strings.Contains(child[strings.Index(child, loaded[1].Title):], "└─") {
				t.Errorf("child title contains hierarchy guides: %q", lines[1])
			}
			if !strings.Contains(plainText(lines[1]), loaded[1].Title) {
				t.Errorf("child title is truncated at width %d: %q", terminalWidth, lines[1])
			}
		})
	}
}

func TestSplitTaskRowsDrawNestedGuidesAndCollapseMarkersInIDColumn(t *testing.T) {
	loaded := []beans.Bean{
		{ID: "root", Title: "Root", Status: "todo", Type: "milestone"},
		{ID: "first", Title: "First", Status: "todo", Type: "feature", Parent: "root"},
		{ID: "grandchild", Title: "Grandchild", Status: "in-progress", Type: "task", Parent: "first"},
		{ID: "last", Title: "Last", Status: "completed", Type: "bug", Parent: "root"},
	}
	model := NewTaskList(loaded)
	width := (splitPaneWidth-1)*3/5 - 2
	lines := model.treePane(width, len(loaded))
	for index, want := range []string{"root", "├─first", "│  └─grandchild", "└─last"} {
		plain := plainText(lines[index])
		if !strings.Contains(plain, want) || !strings.HasSuffix(strings.TrimSpace(plain), loaded[index].Title) {
			t.Errorf("row %d does not show ID hierarchy and plain title: %q", index, plain)
		}
		if got := displayWidth(lines[index]); got != width {
			t.Errorf("row %d width = %d, want %d: %q", index, got, width, lines[index])
		}
	}
	model.collapsed["first"] = true
	model.rebuildRows()
	lines = model.treePane(width, len(model.rows))
	if len(lines) != 3 || !strings.Contains(plainText(lines[1]), "├─+ first") || strings.Contains(strings.Join(lines, "\n"), "grandchild") {
		t.Errorf("collapsed ID column = %q", lines)
	}
}

func TestSplitTaskPaneUsesSixtyPercentOfAvailableWidth(t *testing.T) {
	model := NewTaskList(testBeans())
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
	view := plainText(model.View().Content)
	firstLine := strings.Split(view, "\n")[0]
	leftWidth := (splitPaneWidth - 1) * 3 / 5
	if got := displayWidth(firstLine[:strings.Index(firstLine, "╭ project-a")]); got != leftWidth+1 {
		t.Errorf("detail pane starts at column %d, want %d: %q", got, leftWidth+1, firstLine)
	}
	if got := displayWidth(firstLine); got != splitPaneWidth {
		t.Errorf("split view width = %d, want %d: %q", got, splitPaneWidth, firstLine)
	}
	model = updateTaskList(t, model, key("enter"))
	if detail := plainText(model.View().Content); !strings.Contains(detail, "Task details") || !strings.Contains(detail, "project-a") {
		t.Errorf("full-screen detail is unavailable: %q", detail)
	}
}

func TestSplitTaskRowsKeepLongIDsVisibleWithinPane(t *testing.T) {
	row := taskRow{bean: beans.Bean{ID: "project-extraordinarily-long-identifier-with-more-suffix", Title: "An exceptionally long title", Status: "scrapped", Type: "task"}}
	width := (splitPaneWidth-1)*3/5 - 2
	idWidth := splitTaskIDWidth([]taskRow{row}, nil, nil, width)
	view := splitTaskRowView(row, nil, nil, false, width, idWidth)
	plain := plainText(view)
	if idWidth != width-16 || !strings.Contains(plain, truncate(row.bean.ID, idWidth)) || !strings.Contains(plain, "An exc...") {
		t.Errorf("long ID/title row = %q (id width %d)", plain, idWidth)
	}
	if !strings.HasPrefix(plain, "  "+truncate(row.bean.ID, idWidth)+" T S An exc...") || displayWidth(view) != width {
		t.Errorf("row loses aligned metadata or exceeds pane width: %q", view)
	}
	model := NewTaskList([]beans.Bean{row.bean})
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
	model = updateTaskList(t, model, key("enter"))
	if !strings.Contains(plainText(model.View().Content), row.bean.ID) {
		t.Errorf("full-screen detail does not contain full ID: %q", model.View().Content)
	}
}

func TestSplitTaskRowsEscapeIDAndTitle(t *testing.T) {
	row := taskRow{bean: beans.Bean{ID: "bad\x1bid", Title: "bad\rtitle", Status: "todo", Type: "task"}}
	view := splitTaskRowView(row, nil, nil, false, 40, splitTaskIDWidth([]taskRow{row}, nil, nil, 40))
	if strings.Contains(plainText(view), "\x1b") || strings.Contains(plainText(view), "\r") {
		t.Errorf("row contains raw terminal controls: %q", view)
	}
	for _, want := range []string{`bad\x1bid`, `bad\x0dtitle`} {
		if !strings.Contains(view, want) {
			t.Errorf("row does not contain %q: %q", want, view)
		}
	}
}

func TestTaskListReloadPreservesSelection(t *testing.T) {
	model := NewTaskList(testBeans(), WithTaskLoader(func(bool) ([]beans.Bean, error) {
		return []beans.Bean{
			{ID: "project-c", Title: "Third", Status: "todo", Priority: "normal", Type: "task"},
			{ID: "project-a", Title: "First", Status: "todo", Priority: "normal", Type: "task"},
			{ID: "project-b", Title: "Second", Status: "todo", Priority: "normal", Type: "task", Parent: "project-a"},
		}, nil
	}))
	model = updateTaskList(t, model, key("down"))
	updated, command := model.Update(key("r"))
	if command == nil {
		t.Fatal("reload command is nil")
	}
	list, ok := updated.(TaskList)
	if !ok {
		t.Fatalf("updated model = %T, want TaskList", updated)
	}
	model = updateTaskList(t, list, command())
	if selected := model.rows[model.cursor].bean.ID; selected != "project-b" {
		t.Errorf("selected bean after reload = %q, want project-b", selected)
	}
	if view := unstyled(model.View().Content); !strings.Contains(view, "r reload") {
		t.Errorf("reload help missing from view = %q", view)
	}
}

func TestTaskListTogglesArchivedTasks(t *testing.T) {
	active := []beans.Bean{{ID: "active", Title: "Active", Status: "todo", Type: "task"}}
	archived := append(append([]beans.Bean{}, active...), beans.Bean{ID: "archived", Title: "Archived", Status: "completed", Type: "task"})
	model := NewTaskList(active, WithTaskLoader(func(showArchived bool) ([]beans.Bean, error) {
		if showArchived {
			return archived, nil
		}
		return active, nil
	}))

	updated, command := model.Update(key("a"))
	if command == nil {
		t.Fatal("archive toggle command is nil")
	}
	model = updateTaskList(t, updated.(TaskList), command())
	if !model.showArchived || !equalStringSlices(rowIDs(model.rows), []string{"active", "archived"}) {
		t.Errorf("model after showing archived tasks = %#v", model)
	}
	if view := unstyled(model.View().Content); !strings.Contains(view, "a hide archived") {
		t.Errorf("archive toggle help missing from view = %q", view)
	}

	model = updateTaskList(t, model, key("down"))
	updated, command = model.Update(key("a"))
	if command == nil {
		t.Fatal("archive toggle command is nil")
	}
	model = updateTaskList(t, updated.(TaskList), command())
	if model.showArchived || !equalStringSlices(rowIDs(model.rows), []string{"active"}) || model.rows[model.cursor].bean.ID != "active" {
		t.Errorf("model after hiding archived tasks = %#v", model)
	}
}

func TestTaskListTreatsArchivedTasksAsReadOnly(t *testing.T) {
	active := beans.Bean{ID: "active", Title: "Active", Status: "todo", Type: "task"}
	archived := beans.Bean{ID: "archived", Path: "archive/archived--task.md", Title: "Archived", Status: "todo", Type: "task"}
	claims, updates := 0, 0
	model := NewTaskList([]beans.Bean{active},
		WithTaskLoader(func(showArchived bool) ([]beans.Bean, error) {
			if showArchived {
				return []beans.Bean{active, archived}, nil
			}
			return []beans.Bean{active}, nil
		}),
		WithTaskClaimer(func(string) error { claims++; return nil }),
		WithStatusUpdater(func(string, string) error { updates++; return nil }),
	)
	model = updateTaskList(t, model, tea.WindowSizeMsg{Width: splitPaneWidth, Height: 18})
	updated, command := model.Update(key("a"))
	if command == nil {
		t.Fatal("archive toggle command is nil")
	}
	model = updateTaskList(t, updated.(TaskList), command())
	model = updateTaskList(t, model, key("down"))
	for _, action := range []string{"c", "s"} {
		updated, command := model.Update(key(action))
		model = updated.(TaskList)
		if command != nil || model.showStatus || !strings.Contains(plainText(model.View().Content), "Archived tasks are read-only") {
			t.Errorf("archived task after %q = %#v, command = %v", action, model, command)
		}
	}
	if claims != 0 || updates != 0 {
		t.Errorf("archived task triggered %d claims and %d status updates", claims, updates)
	}
}

func TestTaskListKeepsArchivedVisibilityAfterToggleLoadFailure(t *testing.T) {
	loadError := errors.New("disk unavailable")
	model := NewTaskList(testBeans(), WithTaskLoader(func(bool) ([]beans.Bean, error) {
		return nil, loadError
	}))
	updated, command := model.Update(key("a"))
	if command == nil {
		t.Fatal("archive toggle command is nil")
	}
	model = updateTaskList(t, updated.(TaskList), command())
	if model.showArchived || !errors.Is(model.reloadErr, loadError) {
		t.Errorf("model after archive toggle failure = %#v", model)
	}
}

func TestTaskListUsesTheLatestArchivedToggleRequest(t *testing.T) {
	active := []beans.Bean{{ID: "active", Title: "Active", Status: "todo", Type: "task"}}
	archived := append(append([]beans.Bean{}, active...), beans.Bean{ID: "archived", Title: "Archived", Status: "completed", Type: "task"})
	model := NewTaskList(active, WithTaskLoader(func(showArchived bool) ([]beans.Bean, error) {
		if showArchived {
			return archived, nil
		}
		return active, nil
	}))

	updated, first := model.Update(key("a"))
	if first == nil {
		t.Fatal("first archive toggle command is nil")
	}
	model = updated.(TaskList)
	updated, second := model.Update(key("a"))
	if second == nil {
		t.Fatal("second archive toggle command is nil")
	}
	model = updated.(TaskList)

	model = updateTaskList(t, model, second())
	model = updateTaskList(t, model, first())
	if model.showArchived || model.requestedArchived || !equalStringSlices(rowIDs(model.rows), []string{"active"}) {
		t.Errorf("model after rapid archive toggles = %#v", model)
	}
}

func TestTaskListRefreshesChangedTasksPreservingSelection(t *testing.T) {
	model := NewTaskList(testBeans(), WithTaskLoader(func(bool) ([]beans.Bean, error) {
		return nil, nil
	}))
	model = updateTaskList(t, model, key("down"))
	updated, command := model.Update(taskRefreshMessage{})
	if command == nil {
		t.Fatal("refresh command is nil")
	}
	model = updated.(TaskList)
	loaded := testBeans()
	loaded[1].Title = "Updated second"
	model = updateTaskList(t, model, taskListLoadedMessage{beans: loaded, request: model.loadRequest})
	if model.rows[model.cursor].bean.ID != "project-b" || model.rows[model.cursor].bean.Title != "Updated second" {
		t.Errorf("model after refresh = %#v", model)
	}
}

func TestTaskListRefreshRespectsArchivedVisibility(t *testing.T) {
	active := []beans.Bean{{ID: "active", Title: "Active", Status: "todo", Type: "task"}}
	archived := append(append([]beans.Bean{}, active...), beans.Bean{ID: "archived", Title: "Archived", Status: "completed", Type: "task"})
	model := NewTaskList(active, WithTaskLoader(func(showArchived bool) ([]beans.Bean, error) {
		if showArchived {
			return archived, nil
		}
		return active, nil
	}))
	model.requestedArchived = true
	updated, command := model.Update(taskRefreshMessage{})
	if command == nil {
		t.Fatal("refresh command is nil")
	}
	model = updated.(TaskList)
	message := loadTasks(model.load, model.requestedArchived, model.loadRequest, true)()
	model = updateTaskList(t, model, message)
	if !model.showArchived || !equalStringSlices(rowIDs(model.rows), []string{"active", "archived"}) {
		t.Errorf("model after archived refresh = %#v", model)
	}
}

func TestTaskListDefersRefreshWhileStatusPickerIsOpen(t *testing.T) {
	model := NewTaskList(testBeans(),
		WithTaskLoader(func(bool) ([]beans.Bean, error) { return nil, nil }),
		WithStatusUpdater(func(string, string) error { return nil }),
	)
	model = updateTaskList(t, model, key("s"))
	updated, command := model.Update(taskRefreshMessage{})
	if command == nil {
		t.Fatal("refresh command is nil")
	}
	model = updated.(TaskList)
	if !model.showStatus || model.loadRequest != 0 || model.rows[model.cursor].bean.ID != "project-a" {
		t.Errorf("model after deferred refresh = %#v", model)
	}
}

func TestTaskListIgnoresInFlightRefreshWhileStatusPickerIsOpen(t *testing.T) {
	model := NewTaskList(testBeans(),
		WithTaskLoader(func(bool) ([]beans.Bean, error) { return nil, nil }),
		WithStatusUpdater(func(string, string) error { return nil }),
	)
	updated, command := model.Update(taskRefreshMessage{})
	if command == nil {
		t.Fatal("refresh command is nil")
	}
	model = updated.(TaskList)
	request := model.loadRequest
	model = updateTaskList(t, model, key("s"))
	changed := []beans.Bean{{ID: "replacement", Title: "Replacement", Status: "todo", Type: "task"}}
	model = updateTaskList(t, model, taskListLoadedMessage{beans: changed, request: request, refresh: true})
	if !model.showStatus || model.rows[model.cursor].bean.ID != "project-a" {
		t.Errorf("model after in-flight refresh = %#v", model)
	}
}

func TestTaskListIgnoresStaleRefreshResults(t *testing.T) {
	model := NewTaskList(testBeans(), WithTaskLoader(func(bool) ([]beans.Bean, error) {
		return nil, nil
	}))
	updated, refresh := model.Update(taskRefreshMessage{})
	if refresh == nil {
		t.Fatal("refresh command is nil")
	}
	model = updated.(TaskList)
	firstRequest := model.loadRequest
	updated, reload := model.Update(key("r"))
	if reload == nil {
		t.Fatal("reload command is nil")
	}
	model = updated.(TaskList)
	latest := []beans.Bean{{ID: "latest", Title: "Latest", Status: "todo", Type: "task"}}
	model = updateTaskList(t, model, taskListLoadedMessage{beans: latest, request: model.loadRequest})
	stale := []beans.Bean{{ID: "stale", Title: "Stale", Status: "todo", Type: "task"}}
	model = updateTaskList(t, model, taskListLoadedMessage{beans: stale, request: firstRequest})
	if !equalStringSlices(rowIDs(model.rows), []string{"latest"}) {
		t.Errorf("model after stale refresh = %#v", model)
	}
}

func TestTaskListRefreshErrorsRecover(t *testing.T) {
	model := NewTaskList(testBeans(), WithTaskLoader(func(bool) ([]beans.Bean, error) {
		return nil, nil
	}))
	updated, command := model.Update(taskRefreshMessage{})
	if command == nil {
		t.Fatal("refresh command is nil")
	}
	model = updated.(TaskList)
	loadError := errors.New("disk unavailable")
	model = updateTaskList(t, model, taskListLoadedMessage{err: loadError, request: model.loadRequest})
	if !errors.Is(model.reloadErr, loadError) {
		t.Errorf("refresh error = %v, want %v", model.reloadErr, loadError)
	}
	updated, command = model.Update(taskRefreshMessage{})
	if command == nil {
		t.Fatal("refresh command is nil")
	}
	model = updated.(TaskList)
	model = updateTaskList(t, model, taskListLoadedMessage{beans: testBeans(), request: model.loadRequest})
	if model.reloadErr != nil {
		t.Errorf("refresh error after recovery = %v", model.reloadErr)
	}
}

func TestTaskListReloadExpandsNewAncestorsAndFallsBackForMissingSelection(t *testing.T) {
	model := NewTaskList([]beans.Bean{
		{ID: "root", Title: "Root"},
		{ID: "child", Title: "Child", Parent: "root"},
		{ID: "selected", Title: "Selected"},
	})
	model.collapsed["root"] = true
	model.rebuildRows()
	model.cursor = 1
	model = updateTaskList(t, model, taskListLoadedMessage{beans: []beans.Bean{
		{ID: "root", Title: "Root"},
		{ID: "child", Title: "Child", Parent: "root"},
		{ID: "selected", Title: "Selected", Parent: "root"},
	}})
	if got, want := rowIDs(model.rows), []string{"root", "child", "selected"}; !equalStringSlices(got, want) {
		t.Errorf("visible row IDs after reload = %v, want %v", got, want)
	}
	if selected := model.rows[model.cursor].bean.ID; selected != "selected" {
		t.Errorf("selected bean after reload = %q, want selected", selected)
	}

	model = updateTaskList(t, model, taskListLoadedMessage{beans: []beans.Bean{
		{ID: "root", Title: "Root"},
		{ID: "child", Title: "Child", Parent: "root"},
	}})
	if model.cursor != 1 || model.rows[model.cursor].bean.ID != "child" {
		t.Errorf("selection after selected bean disappears = %q at %d, want child at 1", model.rows[model.cursor].bean.ID, model.cursor)
	}
}

func updateTaskList(t *testing.T, model TaskList, message tea.Msg) TaskList {
	t.Helper()
	updated, _ := model.Update(message)
	list, ok := updated.(TaskList)
	if !ok {
		t.Fatalf("updated model = %T, want TaskList", updated)
	}
	return list
}

func key(value string) tea.KeyPressMsg {
	if value == "tab" {
		return tea.KeyPressMsg(tea.Key{Code: tea.KeyTab})
	}
	if value == "enter" {
		return tea.KeyPressMsg(tea.Key{Code: tea.KeyEnter})
	}
	if value == "up" {
		return tea.KeyPressMsg(tea.Key{Code: tea.KeyUp})
	}
	if value == "down" {
		return tea.KeyPressMsg(tea.Key{Code: tea.KeyDown})
	}
	if value == "end" {
		return tea.KeyPressMsg(tea.Key{Code: tea.KeyEnd})
	}
	if value == "left" {
		return tea.KeyPressMsg(tea.Key{Code: tea.KeyLeft})
	}
	if value == "right" {
		return tea.KeyPressMsg(tea.Key{Code: tea.KeyRight})
	}
	if value == "esc" {
		return tea.KeyPressMsg(tea.Key{Code: tea.KeyEscape})
	}
	return tea.KeyPressMsg(tea.Key{Text: value, Code: rune(value[0])})
}

func unstyled(value string) string { return plainText(value) }

func testBeans() []beans.Bean {
	return []beans.Bean{
		{ID: "project-a", Title: "First", Status: "todo", Priority: "normal", Type: "task"},
		{ID: "project-b", Title: "Second", Status: "todo", Priority: "normal", Type: "task", Parent: "project-a"},
		{ID: "project-c", Title: "Third", Status: "todo", Priority: "normal", Type: "task"},
	}
}

func rowIDs(rows []taskRow) []string {
	ids := make([]string, len(rows))
	for index, row := range rows {
		ids[index] = row.bean.ID
	}
	return ids
}

func rowDepths(rows []taskRow) []int {
	depths := make([]int, len(rows))
	for index, row := range rows {
		depths[index] = row.depth
	}
	return depths
}

func equalIntSlices(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func equalStringSlices(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}
