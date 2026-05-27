package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/hisen/skill-hub/internal/config"
	"github.com/hisen/skill-hub/internal/scanner"
)

// Server serves the web UI and REST API.
type Server struct {
	Scanner    *scanner.Scanner
	Port       int
	ConfigPath string // 配置文件路径，用于 /api/config 的读写
}

// New creates a Server.
func New(sc *scanner.Scanner, port int, configPath string) *Server {
	return &Server{Scanner: sc, Port: port, ConfigPath: configPath}
}

// Start registers routes and starts HTTP.
func (s *Server) Start() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/", s.handleIndex)
	mux.HandleFunc("/api/skills", s.handleSkills)
	mux.HandleFunc("/api/bindings", s.handleBindings)
	mux.HandleFunc("/api/config", s.handleConfig)
	mux.HandleFunc("/api/git/status", s.handleGitStatus)
	mux.HandleFunc("/api/git/pull", s.handleGitPull)
	mux.HandleFunc("/api/git/push", s.handleGitPush)
	mux.HandleFunc("/api/git/diff", s.handleGitDiff)

	addr := fmt.Sprintf(":%d", s.Port)
	log.Printf("skill-hub listening on http://localhost%s", addr)
	return http.ListenAndServe(addr, mux)
}

// handleIndex serves the single-page HTML.
func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, pageHTML)
}

// handleSkills returns all skills with bindings (GET /api/skills).
func (s *Server) handleSkills(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	skills, err := s.Scanner.Scan()
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, skills)
}

// handleBindings handles DELETE /api/bindings?path=<symlink_path>.
func (s *Server) handleBindings(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	symlinkPath := r.URL.Query().Get("path")
	if symlinkPath == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "missing 'path' parameter"})
		return
	}

	if err := s.Scanner.RemoveBinding(symlinkPath); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"ok": "binding removed"})
}

// configPayload 是 /api/config 的 GET 响应 / PUT 请求体。
//
// GlobalDirs 是字符串数组（不是 ';' 分隔的字符串），让前端处理更简单——
// 不用关心分隔符，直接每行一个路径。
type configPayload struct {
	SkillsDir  string   `json:"skills_dir"`
	SearchRoot string   `json:"search_root"`
	GlobalDirs []string `json:"global_dirs"`
	ConfigPath string   `json:"config_path,omitempty"`
}

// handleConfig 处理路径配置的查询与更新。
//
//	GET  /api/config           → 当前 skills_dir / search_root / global_dirs / config_path
//	PUT  /api/config           → body: {skills_dir, search_root, global_dirs?}
//	                              校验通过后写盘 + 热更新 Scanner，立即生效。
func (s *Server) handleConfig(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		writeJSON(w, http.StatusOK, configPayload{
			SkillsDir:  s.Scanner.SkillHubDir,
			SearchRoot: s.Scanner.SearchRoot,
			GlobalDirs: append([]string(nil), s.Scanner.ExtraDirs...),
			ConfigPath: s.ConfigPath,
		})

	case http.MethodPut, http.MethodPost:
		var body configPayload
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid JSON: " + err.Error()})
			return
		}
		skills := strings.TrimSpace(body.SkillsDir)
		search := strings.TrimSpace(body.SearchRoot)
		if skills == "" || search == "" {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "both skills_dir and search_root are required"})
			return
		}

		home, _ := os.UserHomeDir()

		// 展开 ~ 前缀
		if home != "" {
			skills = expandTilde(skills, home)
			search = expandTilde(search, home)
		}
		// 转绝对路径
		if abs, err := filepath.Abs(skills); err == nil {
			skills = abs
		}
		if abs, err := filepath.Abs(search); err == nil {
			search = abs
		}

		// Web API 严格校验：不存在 / 不是目录都直接报错。
		// 不在这里 MkdirAll —— CLI 启动时的自动创建是冷启动兜底，
		// Web 是显式 user action，错路径应该立刻反馈，避免误造目录。
		if info, err := os.Stat(skills); err != nil {
			if os.IsNotExist(err) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("skills_dir %q does not exist", skills)})
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("invalid skills_dir %q: %v", skills, err)})
			return
		} else if !info.IsDir() {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("skills_dir %q is not a directory", skills)})
			return
		}
		if info, err := os.Stat(search); err != nil {
			if os.IsNotExist(err) {
				writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("search_root %q does not exist", search)})
				return
			}
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("invalid search_root %q: %v", search, err)})
			return
		} else if !info.IsDir() {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": fmt.Sprintf("search_root %q is not a directory", search)})
			return
		}

		// global_dirs：仅 Trim + 展开 ~ + 转绝对路径，不强校验存在性
		// （因为这部分路径可能是用户提前规划好但还没创建的；Scanner.UpdateRoots
		// 内部会容忍单项缺失。这跟启动期 New 的容忍策略一致。）
		var globals []string
		for _, g := range body.GlobalDirs {
			g = strings.TrimSpace(g)
			if g == "" {
				continue
			}
			if home != "" {
				g = expandTilde(g, home)
			}
			if abs, err := filepath.Abs(g); err == nil {
				g = abs
			}
			globals = append(globals, g)
		}

		// 热更新 Scanner（带校验 + EvalSymlinks）
		if err := s.Scanner.UpdateRoots(skills, search, globals...); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
			return
		}

		// 落盘配置文件
		if s.ConfigPath != "" {
			cfg := config.Config{
				SkillsDir:  s.Scanner.SkillHubDir,
				SearchRoot: s.Scanner.SearchRoot,
			}
			// globals 落盘用"用户原始输入"（已绝对化），而不是 EvalSymlinks 后的值——
			// 否则 ~/.codebuddy/skills (如果是符号链接) 会被替换成真实路径，
			// 用户下次在抽屉里看会觉得跟自己填的不一样。
			cfg.SetGlobalDirs(globals)
			if err := config.Save(s.ConfigPath, cfg); err != nil {
				// 已经更新内存了；落盘失败仅警告，下次重启会丢失
				log.Printf("warning: saved scanner state but failed to persist config: %v", err)
			}
		}

		writeJSON(w, http.StatusOK, configPayload{
			SkillsDir:  s.Scanner.SkillHubDir,
			SearchRoot: s.Scanner.SearchRoot,
			GlobalDirs: append([]string(nil), s.Scanner.ExtraDirs...),
			ConfigPath: s.ConfigPath,
		})

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// expandTilde 把以 "~" 开头的路径替换为 home。
func expandTilde(p, home string) string {
	if p == "~" {
		return home
	}
	if strings.HasPrefix(p, "~/") {
		return home + p[1:]
	}
	return p
}

// writeJSON encodes v as JSON and writes it to the response.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		log.Printf("json encode error: %v", err)
	}
}
