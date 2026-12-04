#!/bin/bash
# Installs the tools that a Claude Code cloud session needs and the repository does not carry: today, `bd` (beads), which CLAUDE.md says to use for all task tracking.
# It runs at every session start, resume, clear and compact, so it does nothing when the tool is there. It is for cloud sessions only.
set -euo pipefail

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ]; then
  exit 0
fi

# Put the places bd can end up on the PATH, for this script and for the session. The installer below downloads a prebuilt release when there is one for the machine and otherwise builds bd
# from source with `go install` (it did, in the first session here, and took a few minutes; the container is kept afterwards). A source build puts bd in Go's bin directory, and the installer
# then fails with "bd was installed but is not in PATH" unless that directory is already on the PATH, which a fresh container has not got.
gobin="$(go env GOPATH 2>/dev/null || echo "$HOME/go")/bin"
export PATH="$PATH:$gobin:$HOME/.local/bin"
if [ -n "${CLAUDE_ENV_FILE:-}" ]; then
  echo "export PATH=\"\$PATH:$gobin:\$HOME/.local/bin\"" >> "$CLAUDE_ENV_FILE"
fi

# Install bd when it is not there. The installer checks the SHA-256 of a prebuilt release against the release's checksums.txt and refuses to install it if they differ; it does not do that for a
# build from source.
if ! command -v bd >/dev/null 2>&1; then
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  curl -fsSL -o "$tmp/install.sh" https://raw.githubusercontent.com/steveyegge/beads/main/scripts/install.sh
  bash "$tmp/install.sh"
fi
