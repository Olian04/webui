#!/bin/bash
# Installs the tools that a Claude Code cloud session needs and the repository does not carry: today, `bd` (beads), which CLAUDE.md says to use for all task tracking.
# It runs at every session start, resume, clear and compact, so it does nothing when the tool is there. It is for cloud sessions only.
set -euo pipefail

if [ "${CLAUDE_CODE_REMOTE:-}" != "true" ]; then
  exit 0
fi

# The installer puts bd in /usr/local/bin when it can write there. When it cannot it builds it with `go install` (a few minutes, the first time: the container is kept afterwards), which
# puts it in Go's bin directory, and it fails if that directory is not on the PATH. It is put on the PATH here and for the session.
gobin="$(go env GOPATH 2>/dev/null || echo "$HOME/go")/bin"
export PATH="$PATH:$gobin:$HOME/.local/bin"
if [ -n "${CLAUDE_ENV_FILE:-}" ]; then
  echo "export PATH=\"\$PATH:$gobin:\$HOME/.local/bin\"" >> "$CLAUDE_ENV_FILE"
fi

# bd: the installer downloads the release for this machine, and refuses to install it unless its SHA-256 matches the release's checksums.txt.
if ! command -v bd >/dev/null 2>&1; then
  tmp="$(mktemp -d)"
  trap 'rm -rf "$tmp"' EXIT
  curl -fsSL -o "$tmp/install.sh" https://raw.githubusercontent.com/steveyegge/beads/main/scripts/install.sh
  bash "$tmp/install.sh"
fi
