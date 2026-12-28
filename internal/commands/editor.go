package commands

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/kpb/beanstalk/internal/beans"
	"github.com/mattn/go-shellwords"
)

func taskEditorCommand(workingDirectory string, bean beans.Bean) (*exec.Cmd, error) {
	path, err := beans.ActiveFilePath(workingDirectory, bean)
	if err != nil {
		return nil, err
	}

	name := "EDITOR"
	value := strings.TrimSpace(os.Getenv(name))
	if value == "" {
		name = "VISUAL"
		value = strings.TrimSpace(os.Getenv(name))
	}
	if value == "" {
		return nil, errors.New("set EDITOR or VISUAL to an editor command")
	}

	var parser shellwords.Parser
	args, err := parser.Parse(value)
	if err != nil || parser.Position >= 0 || len(args) == 0 || args[0] == "" {
		return nil, fmt.Errorf("invalid %s: use an executable and optional quoted arguments", name)
	}
	executable, err := exec.LookPath(args[0])
	if err != nil {
		return nil, fmt.Errorf("check %s: %w", name, err)
	}
	command := exec.Command(executable, append(args[1:], path)...)
	command.Dir = workingDirectory
	return command, nil
}
