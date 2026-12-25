# ⌨️ todo-cli

A lightweight, Git-integrated CLI task manager written in Go. Keep a plain `TODO.md` in your repo, check off tasks as you work and let native Git hooks handle the rest, no background daemons, no extra databases, no "second Git."

## ⚙️ How It Works

`todo-cli` installs four native Git hooks tagged with `# todo-cli-managed`:

1. **`pre-commit:`** Scans `TODO.md` with checkbox parsing (`-[x]`, `- [ x ]`, `*[X]`, etc.), removes checked tasks, normalizes remaining unchecked checkboxes (`-[]` → `- [ ]`, `*[ ]` → `* [ ]`) while preserving indentation and bullet style, saves removed tasks with their section headings to `TODO_PENDING` inside the Git dir and re-stages `TODO.md`.
2. **`prepare-commit-msg:`** When `autoCommitMessage` is enabled and you run `git commit` without `-m` (and it's not a merge, squash or amend), prepends `commitPrefix` and the completed task names to the commit message editor.
3. **`post-commit:`** Groups completed tasks under their original Markdown headings and appends them to `.todo-log.md` under ``## `<short-hash>` — <commit subject>``, leaving the log file unstaged (gitignored by default), then cleans up `TODO_PENDING`.
4. **`post-rewrite:`** Syncs commit hashes and subjects in `.todo-log.md` whenever you run `git commit --amend` or `git rebase`.

Because your task history lives inside Git itself, `git revert`, `git checkout`, and `git reset` restore `TODO.md` naturally.

## Features

- **Forgiving parsing & auto-normalization:** Accepts flexible whitespace around brackets and normalizes remaining unchecked items to `- [ ]` or `* [ ]` without stripping indentation or bullet characters.
- **Section-aware logging:** Groups completed tasks under their nearest Markdown heading in first-seen order.
- **Worktree & subdirectory safe:** Resolves repo root, `.todorc.json`, hooks directory and `TODO_PENDING` via `git rev-parse` (`--show-toplevel` and `--git-path`).
- **Safe hook management:** Skips existing unmanaged hooks and `hook uninstall` only removes hooks containing the `# todo-cli-managed` marker.

## 📦 Installation

```bash
go install [github.com/Im-1ucky/todo-cli@latest](https://github.com/Im-1ucky/todo-cli@latest)
```

Or build from source:

```bash
git clone [https://github.com/Im-1ucky/todo-cli.git](https://github.com/Im-1ucky/todo-cli.git)
cd todo-cli
go install .
```

## 🚀 Quick Start

Inside any Git repository:

```bash
# Create starter TODO.md and .todorc.json at the repo root
todo-cli init

# Install the four Git hooks
todo-cli hook install
```

To remove the hooks later:

```bash
todo-cli hook uninstall
```

## 📝 Example

**Before commit (`TODO.md`):**

```markdown
# Project TODO

## Features
- [x] Add section grouping
-[] Add README

## Cleanup
*[ ] Remove unused template
-[ x ] Fix worktree pending path
```

**After commit (`TODO.md`):**

```markdown
# Project TODO

## Features
- [ ] Add README

## Cleanup
* [ ] Remove unused template
```

**Logged in `.todo-log.md`:**

```markdown
## `bf0a4e9` — feat: add section grouping
### Features
- [x] Add section grouping
### Cleanup
- [x] Fix worktree pending path
```

## 🔧 Configuration (`.todorc.json`)

Created by `todo-cli init` at the repository root:

```json
{
  "todoFile": "TODO.md",
  "pruneOnCommit": true,
  "autoCommitMessage": true,
  "commitPrefix": "chore: ",
  "removeEmptyHeadings": true,
  "logCompleted": true,
  "logFile": ".todo-log.md"
}
```

- `todoFile:` Path to your todo file (default: `TODO.md`)
- `pruneOnCommit:` Remove checked tasks from `TODO.md` during `pre-commit`
- `autoCommitMessage:` Prepend completed task names when running `git commit` without `-m`
- `commitPrefix:` Prefix added before auto-filled task names (default: `"chore: "`)
- `removeEmptyHeadings:` Remove headings left empty after pruning
- `logCompleted:` Append pruned tasks to the log file on `post-commit` and sync hashes on `post-rewrite`
- `logFile:` Path to the completed-tasks log (default: `.todo-log.md`)
