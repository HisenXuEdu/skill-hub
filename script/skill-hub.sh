#!/usr/bin/env bash
# skill-hub launcher
# 一键入口：管理后台 Web 服务，并把其它子命令透传给真二进制。
#
# 用法:
#   skill-hub              # 启动（或唤起）Web 并打开浏览器
#   skill-hub --stop       # 停止后台进程
#   skill-hub --status     # 查看运行状态
#   skill-hub --log        # tail 后台日志
#   skill-hub --rebuild    # 拉取 skill-hub 仓库最新代码后再重新编译并热替换
#   skill-hub <subcmd> ... # 其它一律透传给真二进制（前台运行）
#                          # 例如: skill-hub ls / skill-hub add pdf / skill-hub config

set -u

# 该脚本可被软链到 PATH 里，需先解析真实路径再推导项目根
SCRIPT_SRC="${BASH_SOURCE[0]}"
while [[ -L "${SCRIPT_SRC}" ]]; do
  link_dir="$( cd "$( dirname "${SCRIPT_SRC}" )" && pwd )"
  SCRIPT_SRC="$( readlink "${SCRIPT_SRC}" )"
  [[ "${SCRIPT_SRC}" != /* ]] && SCRIPT_SRC="${link_dir}/${SCRIPT_SRC}"
done
SCRIPT_DIR="$( cd "$( dirname "${SCRIPT_SRC}" )" && pwd )"   # .../skill-hub/script
SRC_DIR="$( cd "${SCRIPT_DIR}/.." && pwd )"                  # .../skill-hub
BIN_NAME="skill-hub-bin"
BIN="${SRC_DIR}/bin/${BIN_NAME}"
PORT=9090
URL="http://localhost:${PORT}"
LOG="/tmp/skill-hub.log"
PIDFILE="/tmp/skill-hub.pid"

# have: 测试某个命令是否存在；脚本里多处用它做能力嗅探
have() { command -v "$1" >/dev/null 2>&1; }

is_listening() {
  lsof -nP -iTCP:${PORT} -sTCP:LISTEN >/dev/null 2>&1
}

cmd_status() {
  if is_listening; then
    local pid
    pid=$(lsof -nP -iTCP:${PORT} -sTCP:LISTEN -t 2>/dev/null | head -n1)
    echo "running  pid=${pid}  url=${URL}  log=${LOG}"
    return 0
  fi
  echo "not running"
  return 1
}

cmd_stop() {
  if ! is_listening; then
    echo "skill-hub is not running"
    [[ -f "${PIDFILE}" ]] && rm -f "${PIDFILE}"
    return 0
  fi
  local pid
  pid=$(lsof -nP -iTCP:${PORT} -sTCP:LISTEN -t 2>/dev/null | head -n1)
  if [[ -n "${pid}" ]]; then
    echo "stopping skill-hub (pid=${pid})..."
    kill "${pid}" 2>/dev/null
    # 等待最多 5 秒
    for _ in {1..25}; do
      is_listening || break
      sleep 0.2
    done
    if is_listening; then
      echo "graceful stop failed, sending SIGKILL"
      kill -9 "${pid}" 2>/dev/null
    fi
    rm -f "${PIDFILE}"
    echo "stopped"
  fi
}

cmd_log() {
  [[ -f "${LOG}" ]] || { echo "no log file at ${LOG}"; return 1; }
  exec tail -f "${LOG}"
}

# build_binary: 在 SRC_DIR 里编译产物到 ${BIN} (即 bin/skill-hub-bin)
build_binary() {
  if [[ ! -d "${SRC_DIR}" ]]; then
    echo "source dir ${SRC_DIR} does not exist"
    return 1
  fi
  mkdir -p "${SRC_DIR}/bin"
  ( cd "${SRC_DIR}" && go build -o "bin/${BIN_NAME}" . ) || {
    echo "build failed"
    return 1
  }
}

ensure_binary() {
  [[ -x "${BIN}" ]] && return 0
  echo "skill-hub binary not found at ${BIN}, building..."
  build_binary
}

cmd_rebuild() {
  echo "rebuilding ${BIN} ..."
  pull_self || true   # 失败不终止：本地代码也许已是想要的版本
  build_binary || return 1
  echo "rebuilt: ${BIN}"
  # 如果服务在运行，自动重启使新二进制生效
  if is_listening; then
    echo "restarting service..."
    cmd_stop
    cmd_start
  fi
}

# pull_self: 在 SRC_DIR 里执行 git pull，用于 --rebuild 时拉最新代码。
#
# 设计原则——"安静地做对的事，不悄悄破坏用户工作树":
#   1. 不是 git 仓库 → 直接跳过（用户可能是 release tarball 安装）
#   2. 工作区脏 / 暂存区有改动 → 跳过，提示用户，不强行 pull
#   3. 当前分支没有上游 → 跳过，提示
#   4. 默认 --ff-only：避免悄悄产生 merge commit
#   5. 网络失败等 → 返回非零，但调用方 (cmd_rebuild) 不会因此中止整个 rebuild
pull_self() {
  if ! have git; then
    echo "  (git not found, skipping self update)"
    return 0
  fi
  if [[ ! -d "${SRC_DIR}/.git" ]]; then
    echo "  (${SRC_DIR} is not a git checkout, skipping self update)"
    return 0
  fi

  # 工作区脏 → 不动它
  if ! ( cd "${SRC_DIR}" && git diff --quiet && git diff --cached --quiet ) >/dev/null 2>&1; then
    echo "  (working tree has local changes, skipping git pull — commit/stash first if you want updates)"
    return 0
  fi

  # 当前分支没有上游 → 没法 pull
  if ! ( cd "${SRC_DIR}" && git rev-parse --abbrev-ref --symbolic-full-name '@{u}' ) >/dev/null 2>&1; then
    echo "  (current branch has no upstream, skipping git pull)"
    return 0
  fi

  echo "==> pulling latest skill-hub source in ${SRC_DIR}"
  if ( cd "${SRC_DIR}" && git pull --ff-only ); then
    return 0
  else
    echo "  warn: git pull failed, continuing with current source"
    return 1
  fi
}

cmd_start() {
  ensure_binary || return 1

  # 先判断是否需要做首次交互式 setup：配置文件不存在 → 先让用户填两个路径。
  # 这一步要放在 is_listening 检查之前，否则旧进程占着端口会让我们误以为"已经在跑"。
  local cfg
  cfg="$( "${BIN}" config path 2>/dev/null )"
  if [[ -n "${cfg}" && ! -f "${cfg}" ]]; then
    # 若有旧进程在跑（很可能是没配置就被启起来的），先停掉再交互
    if is_listening; then
      echo "detected a running skill-hub but no config file at ${cfg}"
      echo "stopping the old instance to run first-time setup..."
      cmd_stop
    fi
    echo "first-time setup: configuring skill-hub paths..."
    # 用专门的 `config init` 子命令触发交互式 setup：
    #   - 它不会输出无关内容到 stdout，所以理论上可以安全重定向
    #   - 但我们这里**故意不重定向 stdout**，因为 isInteractive() 同时检查
    #     stdin 和 stdout 是否都是 tty —— stdout 一旦被重定向就会回退到
    #     非交互模式，prompt 不会出现，用户会看到"什么都没发生就卡住"。
    if ! "${BIN}" config init; then
      echo "setup aborted, see prompts above"
      return 1
    fi
    [[ -f "${cfg}" ]] && echo "config saved to ${cfg}"
    echo
  fi

  # 已启动 → 直接打开网页
  if is_listening; then
    echo "skill-hub already running on ${URL}"
    open "${URL}" 2>/dev/null || true
    return 0
  fi

  echo "starting skill-hub..."
  # 后台启动并脱离当前终端
  nohup "${BIN}" "$@" >"${LOG}" 2>&1 </dev/null &
  local pid=$!
  echo "${pid}" > "${PIDFILE}"

  # 等待端口就绪（最多 10s）
  for _ in {1..50}; do
    if is_listening; then
      echo "skill-hub started (pid=${pid}), log: ${LOG}"
      open "${URL}"
      return 0
    fi
    # 进程意外退出
    if ! kill -0 "${pid}" 2>/dev/null; then
      echo "skill-hub exited unexpectedly, see ${LOG}:"
      tail -n 20 "${LOG}" 2>/dev/null
      return 1
    fi
    sleep 0.2
  done

  echo "skill-hub did not become ready in 10s, check ${LOG}"
  return 1
}

# 判断第一个参数：
# - 脚本自有管理命令 → 各自处理
# - 空 / 以 '-' 开头的 flag → 启动 Web（flag 一并透传给二进制）
# - 其它（被视为子命令）→ 透传给真二进制，前台执行
first="${1:-}"
case "${first}" in
  --stop|stop)         cmd_stop ;;
  --status|status)     cmd_status ;;
  --log|log)           cmd_log ;;
  --rebuild|rebuild)   cmd_rebuild ;;
  -h|--help|help)
    sed -n '2,13p' "$0"
    ;;
  ""|-*)
    # 空参数 或 仅 flag（如 -port 8080）→ 启动 Web
    cmd_start "$@"
    ;;
  *)
    # 未知非 flag 参数视为子命令，透传给二进制
    ensure_binary || exit 1
    exec "${BIN}" "$@"
    ;;
esac
