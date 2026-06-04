# Skill Hub

> 用 Go 标准库写的小工具，集中管理一份 skill 仓库，再用**符号链接**绑到每个项目里。

<p align="center">
  <img src="docs/images/skill-hub-home.png" alt="Skill Hub Web UI" width="860" />
</p>

- **一份 skill，多处复用** — 中心目录（如 `~/go/src/skills/`）放真身，项目里只放软链
- **Web UI** — 一眼看清谁绑了谁，一键解绑
- **CLI** — `skill-hub ls` / `skill-hub add <skill>`
- **零依赖** — 仅 Go 标准库 + 系统命令

---

## 快速开始

```bash
git clone https://github.com/hisen/skill-hub.git
cd skill-hub && ./install.sh
```

安装脚本会编译二进制并把 launcher 软链到 `PATH` 中第一个可写目录（`~/go/bin → ~/.local/bin → ~/bin → /opt/homebrew/bin → /usr/local/bin`）。

```bash
skill-hub              # 启动 Web UI（首次会问两个路径，回车用默认）
skill-hub ls           # 列出所有 skill
skill-hub add pdf      # 在当前目录创建 ./pdf -> /path/to/skills/pdf
```

### 安装选项

```bash
./install.sh --bin-dir ~/bin       # 指定安装目录
./install.sh --name sh             # 自定义命令名
./install.sh --no-build            # 跳过编译，仅创建软链
./install.sh --uninstall           # 卸载（仅删软链）
```

---

## 命令一览

| 命令 | 说明 |
|---|---|
| `skill-hub` | 启动后台 Web 服务，已运行则只打开浏览器 |
| `skill-hub ls` | 列出所有 skill，按修改时间倒序（`list` 是别名） |
| `skill-hub add <skill> [dir]` | 在项目里创建符号链接 |
| `skill-hub pull` / `push [msg]` | 同步中心 skills 仓库 |
| `skill-hub config [show\|path\|set\|init]` | 查看 / 修改持久化配置 |
| `skill-hub completion <bash\|zsh\|fish>` | 输出 shell 补全脚本 |
| `skill-hub --status` / `--stop` / `--log` / `--rebuild` | 后台进程管理 |

> launcher 把任何未识别的子命令透传给二进制，所以新增功能不用改 launcher。

页面右上角 `>_` 图标会弹出一份完整的 cheat sheet，所有命令都可以一键复制：

<p align="center">
  <img src="docs/images/skill-hub-commands.png" alt="Commands cheat sheet" width="860" />
</p>

---

## Web UI

```bash
skill-hub      # 浏览器自动打开 http://localhost:9090
```

页面展示：

- 中心 skills 目录下的所有 skill
- 每个 skill 被哪些项目绑定（含 `.codebuddy/skills/` 和 `.claude/skills/` 老路径）
- 一键删除某个绑定（仅删符号链接，不动 skill 本体）
- 右上角齿轮可热更新 `skills_dir` / `search_root`，**改完立即生效**，无需重启
- 顶部 **sync** 图标弹出同步面板：查看 worktree diff、一键 `pull` / `push`，无需切到终端

<p align="center">
  <img src="docs/images/skill-hub-sync.png" alt="Sync skills panel" width="860" />
</p>

---

## CLI 示例

```console
$ skill-hub ls
Skills in /Users/hisen/go/src/skills:

#  NAME                             MODIFIED
-  ----                             --------
1  anthropic-frontend-design-1.1.0  2026-05-18 19:16:22
2  ifbook-case                      2026-05-18 17:37:55
3  debug-agent                      2026-04-30 11:28:04
4  skill-creator                    2026-04-15 11:43:16
5  mysql-cli                        2026-04-15 11:42:40

$ skill-hub add pdf ~/projects/my-app
Added skill "pdf" → /Users/hisen/projects/my-app/pdf
```

---

## 配置

首次启动会在终端交互式问两个路径：

```
Skills directory (where individual skill folders live)
  [/Users/you/go/src/skills]:
Search root (parent dir whose subdirs are scanned for project bindings)
  [/Users/you/go/src]:
```

回车接受默认值，或输入自己的路径（支持 `~` 展开）。结果保存到：

```
$XDG_CONFIG_HOME/skill-hub/config.toml   # 通常是 ~/.config/skill-hub/config.toml
```

之后启动直接读文件，不再提示。

### 管理配置

```bash
skill-hub config                            # 查看当前配置
skill-hub config path                       # 仅打印配置文件路径
skill-hub config set skills_dir ~/skills    # 修改某一项
skill-hub config init                       # 重新解析（交互式）
skill-hub config init --all                 # 连 global_dirs 一起重置
```

### 临时覆盖（不写盘）

```bash
skill-hub -skills ~/skills -search ~/projects -port 8080
```

| Flag | 说明 |
|---|---|
| `-skills` | 中心 skills 目录 |
| `-search` | 扫描项目绑定的根目录 |
| `-global` | 额外的全局 skills 目录（逗号分隔，默认 `~/.codebuddy/skills`） |
| `-config` | 配置文件路径 |
| `-port` | Web UI 端口（默认 `9090`） |

**优先级**（高 → 低）：命令行 flag → 环境变量（`SKILL_HUB_*`）→ 配置文件 → 交互提示 → 兜底默认。

---

## Tab 补全

```bash
# 一次性加载到当前 shell
source <(skill-hub completion bash)    # 或 zsh
skill-hub completion fish | source

# 持久化
skill-hub completion bash > ~/.local/share/bash-completion/completions/skill-hub
skill-hub completion zsh  > ~/.zsh/completions/_skill-hub          # 确保在 fpath
skill-hub completion fish > ~/.config/fish/completions/skill-hub.fish
```

补全里 skill 名通过 `skill-hub __skills` 实时获取，**新增 / 重命名 skill 不用重新生成脚本**。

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

# 项目侧绑定（符号链接指回中心仓库）
my-project/
├── pdf -> /path/to/skills/pdf            # 新版默认放项目根
└── .codebuddy/skills/                    # 老路径仍兼容（.claude/skills/ 同理）
    └── pdf -> /path/to/skills/pdf
```

---

## 工作原理

```
PATH 中:  ~/go/bin/skill-hub  ──软链──▶  <project>/script/skill-hub.sh   (launcher)
                                                  │
                                                  │ exec
                                                  ▼
                                         <project>/bin/skill-hub-bin     (Go 二进制)
```

- `script/skill-hub.sh` 处理后台进程管理（`--status` / `--stop` / `--log` / `--rebuild`）
- 其它所有命令（CLI 子命令、Web 启动）都 `exec` 给 `bin/skill-hub-bin`
- 二进制叫 `skill-hub-bin`、放在 `bin/` 子目录，避免和软链 `skill-hub` 冲突

### 项目结构

```
skill-hub/
├── main.go               # CLI 分发
├── internal/
│   ├── config/           # 配置文件读写
│   ├── model/            # Skill / Binding 数据结构
│   ├── scanner/          # 扫描中心目录 & 项目绑定，按需创建/删除符号链接
│   └── server/           # HTTP 服务 + 内嵌单页 UI
├── script/skill-hub.sh   # launcher 脚本（PATH 入口）
├── install.sh            # 安装/卸载脚本
└── README.md
```

### REST API

| Method | Path | 说明 |
|---|---|---|
| `GET` | `/` | 内嵌 HTML SPA |
| `GET` | `/api/skills` | `[{name, path, files, bindings:[...]}]` |
| `DELETE` | `/api/bindings?path=<symlink>` | 删除一个绑定 |
| `GET` | `/api/config` | `{skills_dir, search_root, config_path}` |
| `PUT` | `/api/config` | body 校验通过后热更新 Scanner + 落盘 |

---

## FAQ

**安装脚本提示找不到合适的 bin 目录？**

```bash
mkdir -p ~/.local/bin
echo 'export PATH="$HOME/.local/bin:$PATH"' >> ~/.zshrc && source ~/.zshrc
./install.sh
```

**升级后 Web 服务还在用旧二进制？**

```bash
skill-hub --rebuild && skill-hub --stop && skill-hub
```

**端口被占用？**

```bash
skill-hub --stop                    # 先用 launcher 关
lsof -ti :9090 | xargs kill         # 仍占就强杀
skill-hub -port 8080                # 或换端口
```
