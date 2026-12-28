---
# beanstalk-87uc
title: Edit selected beans in an external editor from the TUI
status: completed
type: feature
priority: normal
created_at: 2026-10-22T03:53:44Z
updated_at: "2026-12-28T03:45:07Z"
parent: beanstalk-3nb0
---
Add an explicit TUI action to edit the selected active bean's Markdown task file in an external editor. Keep Enter/Tab for viewing details; use a separate shortcut (for example, e) for editing. Prefer the user's $EDITOR setting; document any fallback, including $VISUAL, if supported.

Acceptance criteria:
- The edit shortcut works from the task list and detail view, opens the selected bean's file in the configured editor, and returns to the TUI with terminal state restored. Do not launch an editor for archived beans; show a clear read-only message.
- If no usable editor is configured, display actionable guidance instead of exiting. Handle editor launch failures and nonzero exit status without losing the user's file changes.
- After the editor exits, reload and validate project tasks, preserve the selected bean when it still exists, and surface validation/reload errors without silently discarding or rewriting the edited file.
- Avoid executing untrusted task data as a shell command. Specify and test how editor commands with arguments or spaces in paths are handled.
- Update TUI help and documentation; add tests for edit navigation, terminal handoff, archived tasks, error paths, and post-edit reload behavior.