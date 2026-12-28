# TUI Guide

Launch the task browser from an initialized Beans project:

```bash
beanstalk
```

`beanstalk tui` remains available for explicit TUI launches.

The TUI loads active tasks from the configured Beans directory and uses the same task order as `beanstalk list`. It
displays the task hierarchy, with parent/child relationships indented beneath their parent. Archived tasks are hidden by
default and can be shown with `a`. Archived tasks are read-only; attempts to edit, claim, or change their status display a
message without modifying them. On narrow terminals, each list row includes a task's ID, status, priority, type, parent,
and title.

The TUI checks for task-file changes automatically, normally showing them within one second while preserving the
selected task when it remains available.

Press `/` to search task IDs, titles, and Markdown bodies using case-insensitive substring matching. Type to update
matches, use Up/Down to browse them, and press Enter to jump to the selected task (expanding its parents if necessary).
Esc closes search without changing the task selection. Blank queries show no matches. Search follows the current archive
visibility: press `a` from the task list before searching to include archived tasks. Matches update on task reloads;
if a selected match disappears, search selects the first remaining match.

On terminals at least 100 columns wide, the task tree takes roughly 60% of the available space, with the selected task's
details in a pane beside it. Rows show a tree-indented task ID with branch connectors, one-letter type (M/E/F/B/T), and
one-letter status (D draft, T todo, I in-progress, C completed, S scrapped), followed by an aligned task title. Long
titles or IDs are shortened to fit the pane; full-screen details provide more space to read them. Details include the
remaining task metadata, body, parent, children, and milestone progress when the selected task belongs to a milestone.
Press Tab or Enter to open the selected task in a full-screen detail view at any terminal width; press Tab, Enter, or Esc
to return to the task list.
When details exceed the screen height, use the arrow keys or `j`/`k` to scroll; Home and End jump to the beginning and
end of the detail content.

The wide layout keeps keyboard shortcuts in a shared footer below both panes, leaving the panes for task content. Shortcut
keys are cyan and their descriptions are dimmed so the available actions remain easy to scan.
Press `?` to open keyboard help in a centered, bordered overlay. The task list remains visible behind the dimmed overlay;
press `?` or Esc to close it.

## Navigation

| Key | Action |
| --- | --- |
| Up arrow or `k` | Select the previous task, or scroll details up |
| Down arrow or `j` | Select the next task, or scroll details down |
| Home or `g` | Select the first task, or jump to the top of details |
| End or `G` | Select the last task, or jump to the bottom of details |
| `h` or Left arrow | Collapse the selected task or select its parent |
| `l` or Right arrow | Expand the selected task or select its first child |
| Tab or Enter | Toggle the selected task's full-screen detail view |
| Esc | Return from the full-screen detail view to the task list |
| `r` | Reload tasks |
| `a` | Show or hide archived tasks |
| `/` | Search tasks |
| `c` | Claim the selected `todo` task |
| `s` | Change the selected task's status |
| `e` | Edit the selected task file in an external editor |
| `?` | Show keyboard help |
| `q` or Ctrl-C | Exit |

## Status Changes

Press `s` to open the selected task's status picker. Use the arrow keys or `j`/`k` to select `draft`, `todo`,
`in-progress`, `completed`, or `scrapped`, then press Enter to save. Press Esc to cancel. The TUI reloads immediately
after a successful save and retains the selected task when it remains available. Write and reload errors remain visible
without exiting the TUI.

## Claim Tasks

Press `c` to atomically claim a selected `todo` task. Successful claims change its status to `in-progress` and reload
the task list immediately while retaining the selected task. Claim conflicts and other failures are displayed without
exiting the TUI.

## Edit Task Files

Press `e` from the task list or full-screen details to open the selected active task's Markdown file. Set `EDITOR` to an
editor command; if it is unset or blank, Beanstalk uses `VISUAL`. Use an editor command that waits until you close the
file, such as `vim` or `code --wait`.

Beanstalk splits the setting into an executable and arguments using shell-style quotes and escapes, without invoking a
shell or expanding variables. Quote each path or argument that contains spaces. For example, in a POSIX shell:

```bash
export EDITOR='"/path with spaces/editor" --wait'
```

On Windows, single quotes **within the setting** also preserve backslashes in an executable path. The task file's
absolute path is passed as one additional argument. Symlinks to archived files or files outside the configured Beans
directory are not opened.

When the editor exits, the TUI reloads and validates the task files, keeping the selected task if it still exists. If
validation fails, the TUI shows the error and retains the last valid view. To correct the file, edit it again or fix it
outside the TUI and press `r` to reload. Beanstalk leaves the file as the editor saved it.

Use the [CLI guide][cli-guide] to create tasks or update them from scripts.

## Terminal Behavior

Run the TUI in an interactive terminal. It uses the terminal's alternate screen and restores the previous screen when
it exits.

An empty project displays a `No beans found.` message. The list scrolls to keep the selected task visible. Task-file
changes made outside the TUI load automatically; press `r` to force an immediate refresh or retry a failed load. Before
the terminal size is available it renders up to five rows; terminals five rows or shorter use compact list and status
picker views.

[cli-guide]: cli.md
