#!/usr/bin/env bash
# skill-hub launcher
# 一键入口：管理后台 Web 服务，并把其它子命令透传给真二进制。
#
# 用法:
#   skill-hub              # 启动（或唤起）Web 并打开浏览器
#   skill-hub --stop       # 停止后台进程
#   skill-hub --status     # 查看运行状态
#   skill-hub --log        # tail 后台日志
#   skill-hub --rebuild    # 重新编译真二进制（skill-hub-bin）
#   skill-hub <subcmd> ... # 其它一律透传给真二进制（前台运行）
#                          # 例如: skill-hub list / skill-hub add pdf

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
  build_binary || return 1
  echo "rebuilt: ${BIN}"
  # 如果服务在运行，提示一下需要重启才生效
  if is_listening; then
    echo "note: a running instance is using the old binary. Run 'skill-hub --stop' then 'skill-hub' to reload."
  fi
}

cmd_start() {
  # 已启动 → 直接打开网页
  if is_listening; then
    echo "skill-hub already running on ${URL}"
    open "${URL}"
    return 0
  fi

  ensure_binary || return 1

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
    sed -n '2,12p' "$0"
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
