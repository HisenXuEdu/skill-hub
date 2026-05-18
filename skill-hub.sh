#!/usr/bin/env bash
# skill-hub launcher
# 一键启动 skill-hub：未启动则后台拉起，已启动则直接打开网页。
#
# 用法:
#   skill-hub              # 启动（或唤起）并打开浏览器
#   skill-hub --stop       # 停止后台进程
#   skill-hub --status     # 查看运行状态
#   skill-hub --log        # tail 后台日志
#   skill-hub <其它参数>   # 透传给 skill-hub 二进制（仅在首次启动时生效）

set -u

BIN="/Users/hisen/go/src/skill-hub/skill-hub"
SRC_DIR="/Users/hisen/go/src/skill-hub"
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

ensure_binary() {
  if [[ -x "${BIN}" ]]; then
    return 0
  fi
  echo "skill-hub binary not found at ${BIN}, trying to build..."
  if [[ ! -d "${SRC_DIR}" ]]; then
    echo "source dir ${SRC_DIR} does not exist"
    return 1
  fi
  ( cd "${SRC_DIR}" && go build -o skill-hub . ) || {
    echo "build failed"
    return 1
  }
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

case "${1:-}" in
  --stop|stop)     cmd_stop ;;
  --status|status) cmd_status ;;
  --log|log)       cmd_log ;;
  -h|--help|help)
    sed -n '2,9p' "$0"
    ;;
  *)
    cmd_start "$@"
    ;;
esac
