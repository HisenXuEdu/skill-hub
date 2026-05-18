# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

**Skill Hub** is a Go web tool that discovers reusable code "skills" stored in a central directory, finds project-level symlinks (bindings) pointing to those skills, and provides a web UI to manage them. It uses only the Go standard library — no external dependencies.

## Build & Run

```bash
# Build
go build -o skill-hub .

# Run directly
./skill-hub -skills /path/to/skills -search /path/to/projects -port 9090

# Launcher script (background process management)
./skill-hub.sh           # Start and open browser
./skill-hub.sh --stop    # Stop the service
./skill-hub.sh --status  # Check running status
./skill-hub.sh --log     # Tail the log file
```

### Subcommands

```bash
# 列出所有可用 skills（名称 + 包含的文件）
./skill-hub [flags] list

# 在指定项目目录的 .codebuddy/skills/ 下创建指向该 skill 的符号链接
# project-dir 默认为当前目录 "."
./skill-hub [flags] add <skill-name> [project-dir]
```

### CLI Flags (defined in `main.go`)

| Flag | Default | Description |
|------|---------|-------------|
| `-skills` | `/Users/hisen/go/src/skills` | Central skill hub directory |
| `-search` | `/Users/hisen/go/src` | Root to scan for project bindings |
| `-global` | `~/.codebuddy/skills` | Global skills directory |
| `-port` | `9090` | HTTP server port |

## Architecture

The project is split into three internal packages under `internal/`:

- **`model/`** — Data structures: `Skill` (name, path, files, bindings) and `Binding` (project name/path, symlink path)
- **`scanner/`** — Walks `SkillHubDir` to find skills (each subdirectory = one skill), then scans `SearchRoot` for symlinks in `.claude/skills` or `.codebuddy/skills` dirs. Resolves symlink targets with `filepath.EvalSymlinks()` (handles macOS `/tmp → /private/tmp`). `RemoveBinding()` validates a symlink points into the skill-hub before deleting.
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
└── .claude/skills/    ← or .codebuddy/skills/
    └── skill-name -> /path/to/skills/skill-name
```

## Tests

There are currently no test files in this project.
