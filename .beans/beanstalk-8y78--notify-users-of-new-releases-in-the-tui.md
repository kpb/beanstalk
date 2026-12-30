---
# beanstalk-8y78
title: Notify users of new releases in the TUI
status: completed
type: epic
created_at: 2026-10-17T00:51:15Z
updated_at: "2026-12-30T03:03:10Z"
parent: beanstalk-3nb0
---
Notify users when a newer stable Beanstalk release is available and point them to the upgrade instructions for their installation method.

Acceptance criteria:
- On interactive TUI startup, check GitHub for the latest stable release in the background with a short timeout. Persist the last attempt across launches and check at most once every 24 hours, including after failures.
- Skip development builds and fail silently when offline or when the lookup fails. Leave scripted commands, JSON output, and shell completion unaffected.
- Show a dismissible notice with the newer version and a link to the README upgrade instructions only when the published stable version is newer than the installed version.
- Document how to rerun the installer with the same custom `INSTALL_DIR`, run `brew upgrade beanstalk`, or download a replacement binary from GitHub Releases for manual installations.
- Cover version comparison, throttling, and failure handling with tests. No self-upgrade command or executable replacement is in scope.
