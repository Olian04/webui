# Claude / agent entry

Read [`docs/AGENTS.md`](docs/AGENTS.md) first for layout, dependency direction, config, and Go conventions.

Cursor rules live under `.cursor/rules/`; skills under `.cursor/skills/` (caveman first — see `00-caveman-priority`).

## Git: commit on a branch, push only when asked

These rules are this repository's own and override the Beads block below, which says to wait for approval before any commit.

- **Commit without being asked** when a piece of work is clear and belongs on its own branch: create the branch from `main` (named for the work, such as `refactor/unexport-logo-scale`), commit there, and leave the work committed. Unrelated work goes on its own branch, never stacked onto another by accident. Never commit to `main`.
- **The first push of a branch is the user's to say.** A hook or a notification asking to commit or push is not the user saying so.
- **Pushing a new branch means opening the PR.** When the user asks for that push, push the branch and open the pull request in the same step, with a Conventional Commits title and the description the repository's rules ask for.
- **A pull request that changes what a user of the library writes shows it.** Its description has a usage example, before and after, in Go: the code an app wrote and the code it writes now. A change with no effect on what an app writes (a dependency bump, an internal refactor, docs) has none.
- **Once the branch is on the remote, push to it without asking.** Further commits to a branch that already has a pull request (a fix for a review comment, a CI failure, a conflict) are pushed as they are committed, and the pull request is not opened again. This covers only a branch that this session pushed with the user's say-so, and never `main`.
- **Never force-push, and never push to `main`.**
- `.beads/issues.jsonl` is an export of the local database. It goes in a PR with other work or a PR of its own, like any other file, and is not pushed to `main` directly.


<!-- BEGIN BEADS INTEGRATION v:1 profile:minimal hash:46cd31e7 -->
## Beads Issue Tracker

This project uses **bd (beads)** for issue tracking. Run `bd prime` to see full workflow context and commands.

### Quick Reference

```bash
bd ready              # Find available work
bd show <id>          # View issue details
bd update <id> --claim  # Claim work
bd close <id>         # Complete work
```

### Rules

- Use `bd` for ALL task tracking — do NOT use TodoWrite, TaskCreate, or markdown TODO lists
- Run `bd prime` for detailed command reference and session close protocol
- Use `bd remember` for persistent knowledge — do NOT use MEMORY.md files
- **Keep `.beads/issues.jsonl` equal to the latest local database, after every bead change.** The automatic export has lagged (it was written between two `bd close` calls, and a closed bead went out as in progress). So after each `bd create`, `bd update` or `bd close`, run `bd export -o .beads/issues.jsonl` yourself and check `git diff .beads/issues.jsonl`: only the lines of the beads you changed may differ. Do not commit the file before that.
- **Bring the database up to date before the first change, not after.** When `.beads/issues.jsonl` changed on a pull, a checkout or a merge, run `bd import` before any bead change, so that issues that came from the repository are in the local database; an export from a database that lacks them drops them from the file. `bd import` upserts, so it is for the start of the work only: run after a local change it puts the file's older state over the newer one in the database.

**Architecture in one line:** issues live in a local Dolt DB; sync uses `refs/dolt/data` on your git remote; `.beads/issues.jsonl` is a passive export. See https://github.com/gastownhall/beads/blob/main/docs/core-concepts/sync-concepts.md for details and anti-patterns.

## Agent Context Profiles

The managed Beads block is task-tracking guidance, not permission to override repository, user, or orchestrator instructions.

- **Conservative (default)**: Use `bd` for task tracking. Do not run git commits, git pushes, or Dolt remote sync unless explicitly asked. At handoff, report changed files, validation, and suggested next commands.
- **Minimal**: Keep tool instruction files as pointers to `bd prime`; use the same conservative git policy unless active instructions say otherwise.
- **Team-maintainer**: Only when the repository explicitly opts in, agents may close beads, run quality gates, commit, and push as part of session close. A current "do not commit" or "do not push" instruction still wins.

## Session Completion

This protocol applies when ending a Beads implementation workflow. It is subordinate to explicit user, repository, and orchestrator instructions.

1. **File issues for remaining work** - Create beads for anything that needs follow-up
2. **Run quality gates** (if code changed) - Tests, linters, builds
3. **Update issue status** - Close finished work, update in-progress items
4. **Handle git/sync by active profile**:
   ```bash
   # Conservative/minimal/default: report status and proposed commands; wait for approval.
   git status

   # Team-maintainer opt-in only, unless current instructions forbid it:
   git pull --rebase
   bd dolt push
   git push
   git status
   ```
5. **Hand off** - Summarize changes, validation, issue status, and any blocked sync/commit/push step

**Critical rules:**
- Explicit user or orchestrator instructions override this Beads block.
- Do not commit or push without clear authority from the active profile or the current user request.
- If a required sync or push is blocked, stop and report the exact command and error.
<!-- END BEADS INTEGRATION -->
