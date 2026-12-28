//go:build darwin || linux

package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/creack/pty"
)

func TestTUIExecutableSmoke(t *testing.T) {
	project := t.TempDir()
	if err := os.Mkdir(filepath.Join(project, ".beans"), 0o755); err != nil {
		t.Fatalf("creating beans directory: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, ".beans.yml"), []byte("beans:\n  path: .beans\n"), 0o644); err != nil {
		t.Fatalf("writing config: %v", err)
	}
	editor := filepath.Join(project, "test editor")
	script := `#!/bin/sh
set -e
[ -t 0 ] && [ -t 1 ]
stty -a | grep -Eq '(^|[[:space:]])icanon([[:space:];]|$)'
[ "$1" = "--wait" ] && [ "$#" = 2 ]
printf 'EDITOR READY\n'
IFS= read -r response
[ "$response" = save ]
printf '%s\n' '---' 'title: Updated by editor' 'status: todo' '---' > "$2"
`
	if err := os.WriteFile(editor, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	binary := filepath.Join(t.TempDir(), "beanstalk")
	build := exec.Command("go", "build", "-o", binary, ".")
	if output, err := build.CombinedOutput(); err != nil {
		t.Fatalf("building beanstalk: %v\n%s", err, output)
	}

	command := exec.Command(binary)
	command.Dir = project
	command.Env = append(os.Environ(), "TERM=xterm-256color", `EDITOR="`+editor+`" --wait`)
	terminal, err := pty.Start(command)
	if err != nil {
		t.Fatalf("starting TUI: %v", err)
	}
	defer terminal.Close()
	if err := pty.Setsize(terminal, &pty.Winsize{Rows: 24, Cols: 98}); err != nil {
		t.Fatalf("setting terminal size: %v", err)
	}

	exited := make(chan error, 1)
	go func() { exited <- command.Wait() }()
	finished := false
	defer func() {
		if !finished {
			_ = command.Process.Kill()
			<-exited
		}
	}()

	type terminalRead struct {
		text string
		err  error
	}
	reads := make(chan terminalRead)
	ctx := t.Context()
	go func() {
		buffer := make([]byte, 1024)
		for {
			count, err := terminal.Read(buffer)
			select {
			case reads <- terminalRead{string(buffer[:count]), err}:
			case <-ctx.Done():
				return
			}
			if err != nil {
				return
			}
		}
	}()
	readUntil := func(expected string) {
		t.Helper()
		var output bytes.Buffer
		timeout := time.After(5 * time.Second)
		for !bytes.Contains(output.Bytes(), []byte(expected)) {
			select {
			case read := <-reads:
				output.WriteString(read.text)
				if read.err != nil {
					t.Fatalf("did not see %q: %v\n%s", expected, read.err, output.String())
				}
			case <-timeout:
				t.Fatalf("timed out waiting for %q:\n%s", expected, output.String())
			}
		}
	}
	send := func(keys string) {
		t.Helper()
		if _, err := terminal.Write([]byte(keys)); err != nil {
			t.Fatalf("writing %q to terminal: %v", keys, err)
		}
	}

	readUntil("Beanstalk tasks (0)")
	taskFile := filepath.Join(project, ".beans", "project-a--a task.md")
	if err := os.WriteFile(taskFile, []byte("---\ntitle: Ready to edit\nstatus: todo\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	readUntil("Ready to edit")
	send("e")
	readUntil("EDITOR READY")
	send("save\n")
	readUntil("Updated by editor")
	send("q")

	select {
	case err := <-exited:
		finished = true
		if err != nil {
			t.Fatalf("TUI exit error: %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("TUI did not exit after q")
	}
}
