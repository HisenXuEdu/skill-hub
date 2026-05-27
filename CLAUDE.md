# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**Skill Hub** is a Go web tool that discovers reusable code "skills" stored in a central directory, finds project-level symlinks (bindings) pointing to those skills, and provides a web UI to manage them. It uses only the Go standard library — no external dependencies.

## Build & Run

项目结构：launcher 脚本放在 `script/`，编译产物放在 `bin/`，根目录只保留 `install.sh` 作为用户入口。

```bash
# Build（产物输出到 bin/skill-hub-bin）
go build -o bin/skill-hub-bin .

# Run directly
./bin/skill-hub-bin -skills /path/to/skills -search /path/to/projects -port 9090

# Launcher script (background process management + CLI 透传)
./script/skill-hub.sh              # Start and open browser
./script/skill-hub.sh --stop       # Stop the service
./script/skill-hub.sh --status     # Check running status
./script/skill-hub.sh --log        # Tail the log file
./script/skill-hub.sh --rebuild    # 重新编译 bin/skill-hub-bin
./script/skill-hub.sh list         # 透传给二进制：列出所有 skills
./script/skill-hub.sh add pdf      # 透传给二进制：绑定 skill

# 一键安装：编译 + 把 script/skill-hub.sh 软链成 `skill-hub` 放进 PATH
./install.sh
./install.sh --uninstall
```

安装后，任何目录直接敲 `skill-hub <subcmd>`。

### Subcommands

```bash
# 列出所有可用 skills（带序号、按修改时间倒序展示）
./bin/skill-hub-bin [flags] list

# 直接在指定项目目录下创建指向该 skill 的符号链接（即 <project-dir>/<skill-name>）
# project-dir 默认为当前目录 "."
./bin/skill-hub-bin [flags] add <skill-name> [project-dir]
```

### CLI Flags (defined in `main.go`)

| Flag | Default | Description |
|------|---------|-------------|
| `-skills` | First existing of `$SKILL_HUB_SKILLS`, `~/go/src/skills`, `~/skills`, `~/.codebuddy/skills`; if none exists, falls back to `~/go/src/skills` (created on demand) | Central skill hub directory |
| `-search` | First existing of `$SKILL_HUB_SEARCH`, `~/go/src`, `~/projects`, `~` | Root to scan for project bindings |
| `-global` | `~/.codebuddy/skills` | Global skills directory |
| `-port` | `9090` | HTTP server port |

Defaults are derived from `$HOME` / env vars at runtime — no path is hardcoded, so the same binary works across macOS / Linux / different users.

## Architecture

The project is split into three internal packages under `internal/`:

- **`model/`** — Data structures: `Skill` (name, path, files, mod_time, bindings) and `Binding` (project name/path, symlink path)
- **`scanner/`** — Walks `SkillHubDir` to find skills (each subdirectory = one skill), then scans `SearchRoot` for symlinks pointing into the hub. For each project it inspects three locations: `<project>/`, `<project>/.claude/skills/` and `<project>/.codebuddy/skills/`. Resolves symlink targets with `filepath.EvalSymlinks()` (handles macOS `/tmp → /private/tmp`). `RemoveBinding()` validates a symlink points into the skill-hub before deleting.
- **`server/`** — Minimal HTTP server serving a single-page app. The entire UI is embedded as a string constant in `page.go`.

### REST API

```
GET    /              → Embedded HTML SPA
GET    /api/skills    → JSON array of Skill objects with their Bindings
DELETE /api/bindings?path=<symlink_path> → Remove a binding (deletes symlink)
```

### Skill & Binding Layout Convention

```
# Central skills store
skills/
└── skill-name/        ← One subdirectory per skill
    ├── file.py
    └── ...

# Per-project bindings (symlinks into the skills store)
project/
├── skill-name -> /path/to/skills/skill-name   ← new default (placed at project root)
└── .claude/skills/    ← legacy locations still scanned (also .codebuddy/skills/)
    └── skill-name -> /path/to/skills/skill-name
```

## Tests

There are currently no test files in this project.
