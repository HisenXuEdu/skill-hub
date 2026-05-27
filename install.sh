#!/usr/bin/env bash
# install.sh — 安装/卸载 skill-hub
#
# 功能:
#   1. 在项目目录里编译 skill-hub-bin
#   2. 把 skill-hub.sh 软链到 PATH 中的某个 bin 目录（默认 skill-hub）
#
# 用法:
#   ./install.sh                       # 安装到自动挑选的 bin 目录
#   ./install.sh --bin-dir ~/bin       # 指定安装目录
#   ./install.sh --name sh             # 自定义命令名（默认 skill-hub）
#   ./install.sh --no-build            # 跳过编译，仅创建软链
#   ./install.sh --uninstall           # 卸载（删除软链）
#   ./install.sh -h | --help           # 帮助

set -euo pipefail

# 脚本所在目录 = 项目根目录（避免依赖硬编码路径）
SCRIPT_DIR="$( cd "$( dirname "${BASH_SOURCE[0]}" )" && pwd )"
LAUNCHER="${SCRIPT_DIR}/script/skill-hub.sh"
BIN_DIR_OUT="${SCRIPT_DIR}/bin"
BIN_NAME_OUT="skill-hub-bin"
BIN_PATH_OUT="${BIN_DIR_OUT}/${BIN_NAME_OUT}"

CMD_NAME="skill-hub"
TARGET_DIR=""
DO_BUILD=1
ACTION="install"

usage() {
  sed -n '2,14p' "$0"
}

# ---- 解析参数 ----
while [[ $# -gt 0 ]]; do
  case "$1" in
    --bin-dir)   TARGET_DIR="${2:?--bin-dir requires a path}"; shift 2 ;;
    --name)      CMD_NAME="${2:?--name requires a value}"; shift 2 ;;
    --no-build)  DO_BUILD=0; shift ;;
    --uninstall) ACTION="uninstall"; shift ;;
    -h|--help)   usage; exit 0 ;;
    *) echo "unknown option: $1" >&2; usage; exit 1 ;;
  esac
done

# ---- 工具函数 ----
have() { command -v "$1" >/dev/null 2>&1; }

pick_target_dir() {
  # 已指定就直接用
  if [[ -n "${TARGET_DIR}" ]]; then
    echo "${TARGET_DIR}"
    return
  fi
  # 候选目录（按优先级）。挑第一个：存在 + 在 PATH 中 + 可写
  local candidates=(
    "${HOME}/go/bin"
    "${HOME}/.local/bin"
    "${HOME}/bin"
    "/opt/homebrew/bin"
    "/usr/local/bin"
  )
  local d
  for d in "${candidates[@]}"; do
    [[ -d "$d" ]] || continue
    case ":${PATH}:" in *":${d}:"*) ;; *) continue ;; esac
    [[ -w "$d" ]] || continue
    echo "$d"
    return
  done
  # 都不行 → 提示用户自己指定
  return 1
}

build_binary() {
  if ! have go; then
    echo "error: 'go' not found in PATH, please install Go first or use --no-build" >&2
    exit 1
  fi
  echo "==> building ${BIN_PATH_OUT}"
  mkdir -p "${BIN_DIR_OUT}"
  ( cd "${SCRIPT_DIR}" && go build -o "bin/${BIN_NAME_OUT}" . )
  echo "    ok: ${BIN_PATH_OUT}"
}

do_install() {
  # 1) 编译
  if [[ "${DO_BUILD}" -eq 1 ]]; then
    build_binary
  else
    echo "==> skip build"
    [[ -x "${BIN_PATH_OUT}" ]] || {
      echo "warn: ${BIN_PATH_OUT} not found; run without --no-build first" >&2
    }
  fi

  # 2) launcher 必须存在 + 可执行
  [[ -f "${LAUNCHER}" ]] || { echo "error: launcher not found: ${LAUNCHER}" >&2; exit 1; }
  chmod +x "${LAUNCHER}"

  # 3) 决定目标目录
  local bindir
  if ! bindir="$(pick_target_dir)"; then
    cat >&2 <<EOF
error: 找不到合适的 bin 目录（要求：存在 + 在 PATH 中 + 可写）。
请用 --bin-dir <dir> 指定，例如:
  $0 --bin-dir ~/.local/bin

或先把目录加入 PATH，比如在 ~/.zshrc 添加:
  export PATH="\$HOME/.local/bin:\$PATH"
EOF
    exit 1
  fi

  local link="${bindir}/${CMD_NAME}"

  # 4) 已存在但不是符号链接 → 拒绝覆盖，避免破坏用户文件
  if [[ -e "${link}" && ! -L "${link}" ]]; then
    echo "error: ${link} exists and is not a symlink, refuse to overwrite" >&2
    exit 1
  fi

  echo "==> linking ${link} -> ${LAUNCHER}"
  ln -sfn "${LAUNCHER}" "${link}"

  echo
  echo "Installed."
  echo "  command : ${CMD_NAME}"
  echo "  symlink : ${link}"
  echo "  target  : ${LAUNCHER}"
  echo "  binary  : ${BIN_PATH_OUT}"
  echo
  echo "Try:"
  echo "  ${CMD_NAME} --help"
  echo "  ${CMD_NAME} ls"
  echo "  ${CMD_NAME}            # 启动 Web UI"
  echo
  echo "Enable Tab completion (optional):"
  # 提示按当前 shell 名给出最贴合的命令；自动识别 $SHELL
  local curshell
  curshell="$(basename "${SHELL:-bash}")"
  case "${curshell}" in
    zsh)
      echo "  # zsh — 一次性加载到当前 shell:"
      echo "  source <(${CMD_NAME} completion zsh)"
      echo "  # 持久化:"
      echo "  mkdir -p ~/.zsh/completions"
      echo "  ${CMD_NAME} completion zsh > ~/.zsh/completions/_${CMD_NAME}"
      echo "  # 确保 ~/.zshrc 里有: fpath=(~/.zsh/completions \$fpath); autoload -U compinit && compinit"
      ;;
    fish)
      echo "  ${CMD_NAME} completion fish > ~/.config/fish/completions/${CMD_NAME}.fish"
      ;;
    *)
      echo "  # bash — 一次性:"
      echo "  source <(${CMD_NAME} completion bash)"
      echo "  # 持久化:"
      echo "  mkdir -p ~/.local/share/bash-completion/completions"
      echo "  ${CMD_NAME} completion bash > ~/.local/share/bash-completion/completions/${CMD_NAME}"
      ;;
  esac
}

do_uninstall() {
  # 优先卸载用户指定/默认目录里的软链；若指定了 --bin-dir 就只看那一个
  local dirs=()
  if [[ -n "${TARGET_DIR}" ]]; then
    dirs=( "${TARGET_DIR}" )
  else
    dirs=(
      "${HOME}/go/bin"
      "${HOME}/.local/bin"
      "${HOME}/bin"
      "/opt/homebrew/bin"
      "/usr/local/bin"
    )
  fi

  local removed=0 d link target
  for d in "${dirs[@]}"; do
    link="${d}/${CMD_NAME}"
    [[ -L "${link}" ]] || continue
    target="$(readlink "${link}" || true)"
    # 仅删除指向本项目 launcher 的软链，避免误伤同名命令
    if [[ "${target}" == "${LAUNCHER}" ]]; then
      rm -f "${link}"
      echo "removed: ${link}"
      removed=$((removed + 1))
    fi
  done

  if [[ "${removed}" -eq 0 ]]; then
    echo "no skill-hub symlink found pointing to ${LAUNCHER}"
  fi
  echo "（保留 ${BIN_PATH_OUT}，如需删除请手动 rm）"
}

case "${ACTION}" in
  install)   do_install ;;
  uninstall) do_uninstall ;;
esac
