package commands

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/kpb/beanstalk/internal/beans"
	"github.com/kpb/beanstalk/internal/releases"
	"github.com/kpb/beanstalk/internal/tui"
	"github.com/spf13/cobra"
)

func newTUICommand() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Browse Beans-format tasks interactively",
		Args:  cobra.NoArgs,
		RunE:  runTUI,
	}
}

func runTUI(command *cobra.Command, args []string) error {
	workingDirectory, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("getting working directory: %w", err)
	}
	loaded, err := loadTUITasks(workingDirectory, false)
	if err != nil {
		return err
	}
	input, output := command.InOrStdin(), command.OutOrStdout()
	options := []tui.TaskListOption{
		tui.WithTaskLoader(func(showArchived bool) ([]beans.Bean, error) {
			return loadTUITasks(workingDirectory, showArchived)
		}),
		tui.WithTaskEditor(func(bean beans.Bean) (*exec.Cmd, error) {
			return taskEditorCommand(workingDirectory, bean)
		}),
		tui.WithTaskClaimer(func(id string) error {
			_, err := beans.Claim(workingDirectory, id, time.Now())
			return err
		}),
		tui.WithStatusUpdater(func(id, status string) error {
			_, err := beans.UpdateStatus(workingDirectory, id, status, time.Now())
			return err
		}),
	}
	if isTerminal(input) && isTerminal(output) {
		ctx, cancel := context.WithCancel(command.Context())
		defer cancel()
		options = append(options, tui.WithReleaseCheck(func() string {
			return releases.Check(ctx, version)
		}))
	}
	_, err = tea.NewProgram(tui.NewTaskList(loaded, options...), tea.WithInput(input), tea.WithOutput(output)).Run()
	return err
}

func isTerminal(stream any) bool {
	file, ok := stream.(interface{ Fd() uintptr })
	return ok && term.IsTerminal(file.Fd())
}

func loadTUITasks(workingDirectory string, showArchived bool) ([]beans.Bean, error) {
	loaded, err := beans.Load(workingDirectory)
	if err != nil {
		return nil, err
	}
	if !showArchived {
		loaded = beans.Active(loaded)
	}
	beans.Sort(loaded)
	return loaded, nil
}
