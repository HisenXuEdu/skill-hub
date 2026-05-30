package server

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os/exec"
	"strings"
)

// gitChange 表示工作区里的一条变更记录（来源：`git status --porcelain=v1 -z`）。
//
// X / Y 分别是 staged / worktree 的状态字符（见 git-status man page）；
// Path 是工作区相对路径。Renamed 时 OrigPath 非空。
type gitChange struct {
	X        string `json:"x"`
	Y        string `json:"y"`
	Status   string `json:"status"`    // 友好可读：Modified / Added / Deleted / Renamed / Untracked …
	Path     string `json:"path"`
	OrigPath string `json:"orig_path,omitempty"`
}

// gitStatusPayload 是 /api/git/status 的响应体。
type gitStatusPayload struct {
	Dir       string      `json:"dir"`
	Branch    string      `json:"branch"`
	Upstream  string      `json:"upstream,omitempty"`
	Ahead     int         `json:"ahead"`
	Behind    int         `json:"behind"`
	Clean     bool        `json:"clean"`
	Changes   []gitChange `json:"changes"`
	IsGitRepo bool        `json:"is_git_repo"`
	Remote    string      `json:"remote,omitempty"`
	LastCommit *gitCommit `json:"last_commit,omitempty"`
}

type gitCommit struct {
	Hash    string `json:"hash"`
	Short   string `json:"short"`
	Subject string `json:"subject"`
	Author  string `json:"author"`
	Date    string `json:"date"`
}

// gitCmdResult 是 /api/git/pull and /api/git/push 的响应体。
type gitCmdResult struct {
	OK     bool   `json:"ok"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
	Cmd    string `json:"cmd"`
}

// handleGitStatus → GET /api/git/status
//
// 返回 skills 仓库的分支、上游、ahead/behind、当前未提交的变更列表，
// 以及最近一次 commit 摘要。如果 skills 目录不是 git 仓库，
// 仍然返回 200 但 is_git_repo=false，前端据此引导用户初始化。
func (s *Server) handleGitStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dir := s.Scanner.SkillHubDir
	payload := gitStatusPayload{Dir: dir, Changes: []gitChange{}}

	// 先确认是否是 git 仓库
	if _, _, err := runGitCapture(dir, "rev-parse", "--is-inside-work-tree"); err != nil {
		// 不是 git 仓库，或没装 git；返回干净的标志位让前端处理
		writeJSON(w, http.StatusOK, payload)
		return
	}
	payload.IsGitRepo = true

	// 分支名
	if out, _, err := runGitCapture(dir, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		payload.Branch = strings.TrimSpace(out)
	}

	// 上游 + ahead/behind
	if out, _, err := runGitCapture(dir, "rev-parse", "--abbrev-ref", "--symbolic-full-name", "@{u}"); err == nil {
		payload.Upstream = strings.TrimSpace(out)
		if ab, _, err := runGitCapture(dir, "rev-list", "--left-right", "--count", "HEAD..."+payload.Upstream); err == nil {
			// 输出形如 "<ahead>\t<behind>"
			parts := strings.Fields(strings.TrimSpace(ab))
			if len(parts) == 2 {
				fmt.Sscanf(parts[0], "%d", &payload.Ahead)
				fmt.Sscanf(parts[1], "%d", &payload.Behind)
			}
		}
	}

	// remote origin url（仅展示用）
	if out, _, err := runGitCapture(dir, "remote", "get-url", "origin"); err == nil {
		payload.Remote = strings.TrimSpace(out)
	}

	// 最近一次提交
	if out, _, err := runGitCapture(dir, "log", "-1", "--pretty=format:%H%x09%h%x09%an%x09%ad%x09%s", "--date=iso-strict"); err == nil {
		line := strings.TrimSpace(out)
		if line != "" {
			parts := strings.SplitN(line, "\t", 5)
			if len(parts) == 5 {
				payload.LastCommit = &gitCommit{
					Hash:    parts[0],
					Short:   parts[1],
					Author:  parts[2],
					Date:    parts[3],
					Subject: parts[4],
				}
			}
		}
	}

	// porcelain v1 + -z：用 NUL 分隔条目，避免空格/中文路径解析问题
	out, _, err := runGitCapture(dir, "status", "--porcelain=v1", "-z")
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}
	payload.Changes = parsePorcelainZ(out)
	payload.Clean = len(payload.Changes) == 0

	writeJSON(w, http.StatusOK, payload)
}

// parsePorcelainZ 解析 `git status --porcelain=v1 -z` 的输出。
//
// 格式：XY␠path\0[origPath\0]?（仅 R/C 状态有 origPath，且 origPath 紧跟在 path 之后）
//
// 注意：-z 模式下条目以 NUL 结尾，重命名时 "new\0old\0" 共两段。
func parsePorcelainZ(raw string) []gitChange {
	if raw == "" {
		return []gitChange{}
	}
	out := make([]gitChange, 0, 16)
	// 用 SplitAfter+NUL 不方便；直接按 NUL 切片然后状态机扫描
	parts := strings.Split(raw, "\x00")
	// 末尾通常有一个空串
	for i := 0; i < len(parts); i++ {
		entry := parts[i]
		if len(entry) < 4 {
			continue
		}
		x, y := string(entry[0]), string(entry[1])
		// entry[2] 是空格分隔符
		path := entry[3:]
		ch := gitChange{X: x, Y: y, Path: path, Status: describeStatus(x, y)}
		// 重命名 / 拷贝：下一段是 origPath
		if x == "R" || x == "C" || y == "R" || y == "C" {
			if i+1 < len(parts) {
				ch.OrigPath = parts[i+1]
				i++
			}
		}
		out = append(out, ch)
	}
	return out
}

// describeStatus 把 git porcelain 的 XY 码翻译成可读的状态名。
//
// 优先考虑用户视角的"发生了什么"，而不是严格区分 staged / unstaged
// （Web UI 里我们做的就是 `git add -A` 然后 commit）。
func describeStatus(x, y string) string {
	switch {
	case x == "?" && y == "?":
		return "Untracked"
	case x == "!" && y == "!":
		return "Ignored"
	case x == "A" || y == "A":
		return "Added"
	case x == "D" || y == "D":
		return "Deleted"
	case x == "R" || y == "R":
		return "Renamed"
	case x == "C" || y == "C":
		return "Copied"
	case x == "U" || y == "U":
		return "Conflict"
	case x == "M" || y == "M":
		return "Modified"
	case x == "T" || y == "T":
		return "TypeChanged"
	default:
		return strings.TrimSpace(x + y)
	}
}

// handleGitPull → POST /api/git/pull
func (s *Server) handleGitPull(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	dir := s.Scanner.SkillHubDir
	stdout, stderr, err := runGitCapture(dir, "pull", "--ff-only")
	res := gitCmdResult{
		OK:     err == nil,
		Stdout: stdout,
		Stderr: stderr,
		Cmd:    "git pull --ff-only",
	}
	if err != nil {
		// 业务错误（pull 失败等）也走 200，但 ok=false，方便前端用同一管道展示
		writeJSON(w, http.StatusOK, res)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

// pushRequest 是 /api/git/push 的请求体。
type pushRequest struct {
	Message string `json:"message"`
}

// handleGitPush → POST /api/git/push  body: {"message":"…"}
//
// 流程：git add -A → 若无 staged 改动则跳过 commit，直接 push；
// 否则 commit -m <msg> 后 push。
func (s *Server) handleGitPush(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	var body pushRequest
	if r.ContentLength > 0 {
		// 容忍空 body：用默认 message
		_ = json.NewDecoder(r.Body).Decode(&body)
	}
	msg := strings.TrimSpace(body.Message)
	if msg == "" {
		msg = "update skills"
	}

	dir := s.Scanner.SkillHubDir
	var combinedOut, combinedErr bytes.Buffer
	appendOut := func(label, out, errOut string) {
		if out != "" {
			fmt.Fprintf(&combinedOut, "$ %s\n%s\n", label, strings.TrimRight(out, "\n"))
		} else {
			fmt.Fprintf(&combinedOut, "$ %s\n", label)
		}
		if errOut != "" {
			fmt.Fprintf(&combinedErr, "$ %s\n%s\n", label, strings.TrimRight(errOut, "\n"))
		}
	}

	// 1) git add -A
	out, errOut, err := runGitCapture(dir, "add", "-A")
	appendOut("git add -A", out, errOut)
	if err != nil {
		writeJSON(w, http.StatusOK, gitCmdResult{OK: false, Stdout: combinedOut.String(), Stderr: combinedErr.String(), Cmd: "git add -A"})
		return
	}

	// 2) 判断是否有 staged 改动
	hasStaged := true
	cmd := exec.Command("git", "diff", "--cached", "--quiet")
	cmd.Dir = dir
	if err := cmd.Run(); err == nil {
		hasStaged = false
	}

	if hasStaged {
		out, errOut, err = runGitCapture(dir, "commit", "-m", msg)
		appendOut(fmt.Sprintf("git commit -m %q", msg), out, errOut)
		if err != nil {
			writeJSON(w, http.StatusOK, gitCmdResult{OK: false, Stdout: combinedOut.String(), Stderr: combinedErr.String(), Cmd: "git commit"})
			return
		}
	} else {
		fmt.Fprintln(&combinedOut, "# nothing to commit, working tree clean (will still push to sync ahead commits)")
	}

	// 3) git push
	out, errOut, err = runGitCapture(dir, "push")
	appendOut("git push", out, errOut)
	res := gitCmdResult{
		OK:     err == nil,
		Stdout: combinedOut.String(),
		Stderr: combinedErr.String(),
		Cmd:    "git add -A && git commit -m <msg> && git push",
	}
	writeJSON(w, http.StatusOK, res)
}

// handleGitDiff → GET /api/git/diff?path=<workspace-relative path>
//
// 同时返回 staged 和 worktree 两份 diff。对 untracked 文件特殊处理：
// 用 `git diff --no-index /dev/null <path>` 模拟"全部新增"的 diff。
func (s *Server) handleGitDiff(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	path := r.URL.Query().Get("path")
	if path == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing 'path' parameter"})
		return
	}
	// 防止 path 越界到仓库外：禁止 ".." 段
	if strings.Contains(path, "..") {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid path"})
		return
	}

	dir := s.Scanner.SkillHubDir

	// 先看是否 tracked
	tracked := true
	cmd := exec.Command("git", "ls-files", "--error-unmatch", "--", path)
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		tracked = false
	}

	type diffPayload struct {
		Path     string `json:"path"`
		Tracked  bool   `json:"tracked"`
		Staged   string `json:"staged,omitempty"`
		Worktree string `json:"worktree,omitempty"`
		Raw      string `json:"raw,omitempty"`
	}
	payload := diffPayload{Path: path, Tracked: tracked}

	if !tracked {
		// untracked → 模拟"新增全文"的 diff
		out, _, _ := runGitCapture(dir, "diff", "--no-index", "--", "/dev/null", path)
		payload.Raw = out
		writeJSON(w, http.StatusOK, payload)
		return
	}

	stagedOut, _, _ := runGitCapture(dir, "diff", "--cached", "--", path)
	worktreeOut, _, _ := runGitCapture(dir, "diff", "--", path)
	payload.Staged = stagedOut
	payload.Worktree = worktreeOut
	writeJSON(w, http.StatusOK, payload)
}

// runGitCapture 在 dir 下运行 git，并把 stdout/stderr 分别捕获返回。
//
// 与 main.go 里 runGit() 的关键区别：本函数不会 Fatal，
// 而是把错误返回给调用方决定如何向 API 客户端汇报。
func runGitCapture(dir string, args ...string) (string, string, error) {
	cmd := exec.Command("git", args...) // NOCA:yunding/go/command-injection(设计如此)
	cmd.Dir = dir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	return stdout.String(), stderr.String(), err
}
