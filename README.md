# Skill Hub

一个用 Go 标准库实现的小型 Web 工具，用来集中管理"skill"（可复用的代码/文档目录）并把它们以**符号链接**的形式绑定到具体项目里。

- **中心 skills 目录**：所有 skill 的真身（例如 `~/go/src/skills/`），每个 skill 是一个子目录
- **项目绑定**：在项目根目录下直接创建符号链接指向 skill（也兼容老路径 `.codebuddy/skills/` 和 `.claude/skills/`）
- **Web UI**：浏览器里查看哪些项目绑定了哪些 skill，并能一键解绑
- **CLI**：`skill-hub ls` / `skill-hub add <skill> [project-dir]`

依赖：仅 Go 标准库 + macOS/Linux 系统命令。

---

## 安装

### 一键安装

```bash
git clone https://github.com/hisen/skill-hub.git
cd skill-hub
./install.sh
```

安装脚本会做两件事：

1. 在项目目录执行 `go build -o bin/skill-hub-bin .`，生成真二进制
2. 把 `script/skill-hub.sh`（launcher）软链成 `skill-hub`，放进 `PATH` 中第一个可写的 bin 目录

候选目录按以下顺序自动挑选（要求：存在 + 在 `PATH` 中 + 可写）：

```
~/go/bin → ~/.local/bin → ~/bin → /opt/homebrew/bin → /usr/local/bin
```

安装完成后，任何目录直接执行：

```bash
skill-hub --help
skill-hub ls
skill-hub             # 启动 Web UI
```

### 安装选项

```bash
./install.sh --bin-dir ~/bin       # 指定安装目录
./install.sh --name sh             # 自定义命令名（默认 skill-hub）
./install.sh --no-build            # 跳过编译，仅创建软链
./install.sh --uninstall           # 卸载（仅删除软链，保留二进制）
./install.sh --help
```

### 手动安装（可选）

```bash
# 1. 编译（产物输出到 bin/）
go build -o bin/skill-hub-bin .

# 2. 软链 launcher 到 PATH 中的某个目录
ln -sfn "$PWD/script/skill-hub.sh" ~/go/bin/skill-hub
```

### 卸载

```bash
./install.sh --uninstall
```

只会删除指向本项目 launcher 的软链；如需删除编译产物：

```bash
rm bin/skill-hub-bin
```

---

## 使用

安装后，统一入口是 `skill-hub`。它是 launcher 脚本，根据参数分发：

| 命令 | 行为 |
|------|------|
| `skill-hub` | 启动后台 Web 服务（已运行则只打开浏览器） |
| `skill-hub --status` | 查看后台运行状态 |
| `skill-hub --stop` | 停止后台进程 |
| `skill-hub --log` | `tail -f` 后台日志（`/tmp/skill-hub.log`） |
| `skill-hub --rebuild` | 拉取 skill-hub 仓库最新代码后重新编译 `skill-hub-bin`（脏工作区会自动跳过 pull） |
| `skill-hub --help` | 显示帮助 |
| `skill-hub ls` | 列出中心 skills 目录下的所有 skill（`list` 是别名） |
| `skill-hub add <skill> [project-dir]` | 在项目里创建指向该 skill 的符号链接 |
| `skill-hub pull` | `git pull` 中心 skills 仓库 |
| `skill-hub push [msg]` | `git add -A` + `commit` + `push` 中心 skills 仓库 |
| `skill-hub config [show\|path\|set\|init]` | 查看/修改/重新初始化持久化的路径配置 |
| `skill-hub completion <bash\|zsh\|fish>` | 输出对应 shell 的 Tab 补全脚本 |
| `skill-hub <flags>` | 仅 flag 时按"启动 Web"处理，flag 透传给二进制 |
| `skill-hub <其它>` | 透传给真二进制，前台执行 |

> 第一个参数若以 `-` 开头（如 `-port 8080`）会被视为启动 Web 时的 flag；其它非 flag 词都会透传给 `skill-hub-bin`，因此未来新增子命令无需修改 launcher。

### 启动 Web UI

```bash
skill-hub
# 浏览器自动打开 http://localhost:9090
```

页面会展示：

- 中心 skills 目录下的所有 skill
- 每个 skill 被哪些项目绑定（带 `.codebuddy/skills/...` 或 `.claude/skills/...` 路径）
- 一键删除某个绑定（仅删除符号链接，不动 skill 本体）
- 右上角齿轮按钮里可直接编辑 `skills_dir` / `search_root`：保存后**立即热更新生效**并写入配置文件，无需重启服务

### 列出所有 skills

按修改时间倒序展示，带序号和最后修改时间：

```bash
skill-hub ls
# Skills in /Users/hisen/go/src/skills:
#
# #  NAME                             MODIFIED
# -  ----                             --------
# 1  anthropic-frontend-design-1.1.0  2026-05-18 19:16:22
# 2  ifbook-case                      2026-05-18 17:37:55
# 3  debug-agent                      2026-04-30 11:28:04
# 4  skill-creator                    2026-04-15 11:43:16
# 5  mysql-cli                        2026-04-15 11:42:40
```

> `skill-hub list` 仍可使用，是 `ls` 的别名。

### 绑定 skill 到项目

```bash
# 在当前目录创建 ./pdf → /path/to/skills/pdf
skill-hub add pdf

# 指定项目目录
skill-hub add pdf ~/projects/my-app
```

成功输出：

```
Added skill "pdf" → /Users/hisen/projects/my-app/pdf
```

### 自定义中心目录 / 端口

#### 首次启动会交互式让你输入两个路径

第一次跑 `skill-hub`（或 `skill-hub ls`、`skill-hub config show` 之外的任何命令）时，会在终端里弹出问答：

```
First-time setup: please provide two paths (press Enter to accept the suggested default).
  Skills directory (where individual skill folders live)
    [/Users/you/go/src/skills]:
  Search root (parent dir whose subdirs are scanned for project bindings)
    [/Users/you/go/src]:
```

直接回车接受建议值，或输入自己的路径（支持 `~` 展开）。输入完成后会保存到：

```
$XDG_CONFIG_HOME/skill-hub/config.toml   # 通常 ~/.config/skill-hub/config.toml
```

之后每次启动都直接读这个文件，不再提示。

#### 管理配置

```bash
skill-hub config             # = config show，查看当前配置 + 文件路径
skill-hub config path        # 仅打印配置文件路径
skill-hub config set skills_dir ~/skills          # 修改某一项
skill-hub config set search_root ~/projects
skill-hub config init                             # 重置 skills_dir / search_root，重新解析（TTY 下交互，否则用兜底）
skill-hub config init --all                       # 连 global_dirs 一起清空再重新解析
```

#### 用 flag / 环境变量临时覆盖

启动 Web 时可传 flag（必须写在子命令前）：

```bash
skill-hub -skills ~/skills -search ~/projects -port 8080
```

flag 和环境变量只是**临时覆盖**，不会写入配置文件。

| Flag | 说明 |
|------|------|
| `-skills` | 中心 skills 目录（覆盖配置文件 / `$SKILL_HUB_SKILLS`） |
| `-search` | 扫描项目绑定的根目录（覆盖配置文件 / `$SKILL_HUB_SEARCH`） |
| `-config` | 配置文件路径，默认 `~/.config/skill-hub/config.toml` |
| `-global` | 额外扫描的全局 skills 目录（默认 `~/.codebuddy/skills`，逗号分隔） |
| `-port` | Web UI 端口（默认 `9090`） |

**优先级**（高到低）：命令行 flag → 环境变量 → 配置文件 → 交互式提示 → 兜底默认（`~/go/src/skills` / `$HOME`，仅非交互场景如 CI）。

---

## Tab 补全

`skill-hub completion <shell>` 会输出对应 shell 的补全脚本，支持 **bash / zsh / fish**。补全覆盖：

- 顶层动词：`list` / `add` / `pull` / `push` / `config` / `completion` / `--status` / `--stop` / `--log` / `--rebuild`
- 启动 Web 时的 flag：`-skills` / `-search` / `-global` / `-config` / `-port`
- `add <skill>` 的第一个参数从 `skill-hub __skills` 实时拉取，第二个参数补目录
- `config <show|path|set|init>`；`config set <key>` 进一步补 `skills_dir` / `search_root` / `global_dirs`
- `completion <bash|zsh|fish>`

### 一次性加载到当前 shell

```bash
# bash
source <(skill-hub completion bash)

# zsh
source <(skill-hub completion zsh)

# fish
skill-hub completion fish | source
```

### 持久化

```bash
# bash（用户级）
mkdir -p ~/.local/share/bash-completion/completions
skill-hub completion bash > ~/.local/share/bash-completion/completions/skill-hub

# zsh（确保 fpath 包含该目录）
mkdir -p ~/.zsh/completions
skill-hub completion zsh > ~/.zsh/completions/_skill-hub
# ~/.zshrc 里：
#   fpath=(~/.zsh/completions $fpath)
#   autoload -U compinit && compinit

# fish
skill-hub completion fish > ~/.config/fish/completions/skill-hub.fish
```

> 补全脚本里通过 `skill-hub __skills` 动态获取 skill 名，所以新增/重命名 skill **无需重新生成补全脚本**。

---

## 目录约定

```
# 中心 skills 仓库（一个 skill = 一个子目录）
skills/
├── pdf/
│   ├── SKILL.md
│   └── scripts/...
└── mysql-cli/
    └── SKILL.md

# 项目侧绑定（符号链接指回中心仓库，新版默认放在项目根）
my-project/
├── pdf -> /path/to/skills/pdf
└── .codebuddy/skills/        # 老路径仍兼容（.claude/skills/ 同理）
    └── pdf -> /path/to/skills/pdf
```

---

## 工作原理

```
PATH 中:  ~/go/bin/skill-hub  ──软链──▶  <project>/script/skill-hub.sh   (launcher 脚本)
                                                  │
                                                  │ exec
                                                  ▼
                                         <project>/bin/skill-hub-bin     (Go 二进制)
```

- `script/skill-hub.sh` 处理后台进程管理（`--status` / `--stop` / `--log` / `--rebuild`）
- 其它一切（CLI 子命令、Web 启动）都 `exec` 给 `bin/skill-hub-bin`
- 二进制叫 `skill-hub-bin`、放在 `bin/` 子目录，命名与位置都避免和软链 `skill-hub` 冲突

---

## 项目结构

```
skill-hub/
├── main.go               # CLI 分发：list / add / 启动 Web
├── internal/
│   ├── model/            # Skill / Binding 数据结构
│   ├── scanner/          # 扫描中心目录 & 项目绑定，按需删除/创建符号链接
│   └── server/           # HTTP 服务 + 内嵌单页 UI
├── script/
│   └── skill-hub.sh      # launcher 脚本（PATH 入口）
├── bin/
│   └── skill-hub-bin     # 编译产物（go build -o bin/skill-hub-bin .）
├── install.sh            # 安装/卸载脚本
├── .gitignore
└── README.md
```

### REST API

```
GET    /                                 → 内嵌 HTML SPA
GET    /api/skills                       → JSON: [{name, path, files, bindings:[...]}]
DELETE /api/bindings?path=<symlink_path> → 删除一个绑定（符号链接）
GET    /api/config                       → {skills_dir, search_root, config_path}
PUT    /api/config                       → body: {skills_dir, search_root}; 校验通过后热更新 Scanner + 落盘
```

---

## 常见问题

**Q: 安装脚本报"找不到合适的 bin 目录"？**

说明你的 `PATH` 里没有任何"可写 + 已存在"的目录。解决：

```bash
mkdir -p ~/.local/bin
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc
source ~/.zshrc
./install.sh
```

**Q: 升级后 Web 服务仍用旧二进制？**

```bash
skill-hub --rebuild   # 重新编译
skill-hub --stop      # 停止旧进程
skill-hub             # 再启动
```

**Q: 端口被占用？**

```bash
skill-hub --stop                          # 先尝试用 launcher 关
lsof -ti :9090 | xargs kill               # 仍占用就强杀
skill-hub -port 8080                      # 或换端口启动
```
