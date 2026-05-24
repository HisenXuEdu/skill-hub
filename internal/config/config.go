// Package config 负责加载 / 保存 skill-hub 的用户配置。
//
// 配置文件默认位置: $XDG_CONFIG_HOME/skill-hub/config.toml
// (回退 ~/.config/skill-hub/config.toml)
//
// 文件格式是极简的 "key = value" (单行字符串)，不依赖外部 toml 库；
// 字符串值用双引号包起来，反斜杠转义。三个键：
//
//   skills_dir  = "/abs/path/to/skills"
//   search_root = "/abs/path/to/projects-root"
//   global_dirs = "/path/a;/path/b"   # 分号分隔的多个全局 skills 目录，可为空
//
// 行首 '#' 表示注释；空行忽略。
package config

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Config 是落盘到配置文件里的几个核心路径。
//
// GlobalDirs 是用 ";" 分隔的字符串列表入口；为了方便上层使用，
// 我们提供 GlobalDirsList / SetGlobalDirs 两个 helper，避免外部代码到处 strings.Split。
type Config struct {
	SkillsDir  string
	SearchRoot string
	// GlobalDirs 是 ';' 分隔的多个全局 skills 目录路径，
	// 例如 "/root/.codebuddy/skills;/etc/skill-hub/skills"。
	// 设计成单字符串而不是 []string 是为了让 Config 维持 comparable，
	// main.go 里用 `newCfg != cfg` 做"是否需要回写"判断时不会因 slice 退化为不可比较。
	GlobalDirs string
}

// GlobalDirsList 把 GlobalDirs 字段拆成路径数组（去空、Trim）。
func (c Config) GlobalDirsList() []string {
	if c.GlobalDirs == "" {
		return nil
	}
	parts := strings.Split(c.GlobalDirs, ";")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// SetGlobalDirs 用一组路径覆盖 GlobalDirs（自动 trim、去空、去重）。
func (c *Config) SetGlobalDirs(dirs []string) {
	seen := make(map[string]struct{}, len(dirs))
	out := make([]string, 0, len(dirs))
	for _, d := range dirs {
		d = strings.TrimSpace(d)
		if d == "" {
			continue
		}
		if _, ok := seen[d]; ok {
			continue
		}
		seen[d] = struct{}{}
		out = append(out, d)
	}
	c.GlobalDirs = strings.Join(out, ";")
}

// DefaultPath 返回默认的配置文件路径，遵循 XDG 风格。
func DefaultPath() string {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "skill-hub", "config.toml")
	}
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		// 极端兜底，相对路径，至少不会 panic
		return filepath.Join(".config", "skill-hub", "config.toml")
	}
	return filepath.Join(home, ".config", "skill-hub", "config.toml")
}

// Load 从指定路径读取配置。文件不存在不算错误，返回零值 Config 和 nil error。
func Load(path string) (Config, error) {
	var c Config

	f, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return c, fmt.Errorf("open config %q: %w", path, err)
	}
	defer f.Close()

	scn := bufio.NewScanner(f)
	lineNo := 0
	for scn.Scan() {
		lineNo++
		line := strings.TrimSpace(scn.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := splitKV(line)
		if !ok {
			return c, fmt.Errorf("config %s:%d: invalid syntax: %q", path, lineNo, line)
		}
		switch k {
		case "skills_dir":
			c.SkillsDir = v
		case "search_root":
			c.SearchRoot = v
		case "global_dirs":
			c.GlobalDirs = v
		default:
			// 未知键忽略，前向兼容
		}
	}
	if err := scn.Err(); err != nil {
		return c, fmt.Errorf("read config %q: %w", path, err)
	}
	return c, nil
}

// Save 把配置写入指定路径，必要时创建父目录。
// 写入是原子的：先写到 .tmp 再 rename。
func Save(path string, c Config) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("mkdir config dir: %w", err)
	}

	var sb strings.Builder
	sb.WriteString("# skill-hub configuration\n")
	sb.WriteString("# Edit this file or delete it and rerun `skill-hub` to reconfigure.\n\n")
	sb.WriteString(fmt.Sprintf("skills_dir  = %s\n", quote(c.SkillsDir)))
	sb.WriteString(fmt.Sprintf("search_root = %s\n", quote(c.SearchRoot)))
	// global_dirs 始终写出（即使为空），方便用户看到这个键的存在
	sb.WriteString(fmt.Sprintf("global_dirs = %s\n", quote(c.GlobalDirs)))

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(sb.String()), 0o644); err != nil {
		return fmt.Errorf("write config tmp: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("rename config: %w", err)
	}
	return nil
}

// splitKV 解析一行 `key = "value"`（值必须是双引号字符串）。
func splitKV(line string) (key, val string, ok bool) {
	eq := strings.IndexByte(line, '=')
	if eq < 0 {
		return "", "", false
	}
	key = strings.TrimSpace(line[:eq])
	rhs := strings.TrimSpace(line[eq+1:])
	if key == "" || len(rhs) < 2 {
		return "", "", false
	}
	// 必须是双引号字符串
	if rhs[0] != '"' {
		return "", "", false
	}
	v, err := unquote(rhs)
	if err != nil {
		return "", "", false
	}
	return key, v, true
}

// quote 把字符串转成带双引号的字面量，转义 \ 和 "。
func quote(s string) string {
	var b strings.Builder
	b.Grow(len(s) + 2)
	b.WriteByte('"')
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch c {
		case '\\', '"':
			b.WriteByte('\\')
			b.WriteByte(c)
		case '\n':
			b.WriteString(`\n`)
		default:
			b.WriteByte(c)
		}
	}
	b.WriteByte('"')
	return b.String()
}

// unquote 解析双引号字符串字面量（必须以 " 开头、" 结尾，支持 \\ \" \n 转义）。
func unquote(s string) (string, error) {
	if len(s) < 2 || s[0] != '"' {
		return "", fmt.Errorf("not a quoted string")
	}
	var b strings.Builder
	i := 1
	for i < len(s) {
		c := s[i]
		if c == '"' {
			// 结尾允许有尾随空格 / 注释
			rest := strings.TrimSpace(s[i+1:])
			if rest != "" && !strings.HasPrefix(rest, "#") {
				return "", fmt.Errorf("trailing garbage after string: %q", rest)
			}
			return b.String(), nil
		}
		if c == '\\' && i+1 < len(s) {
			next := s[i+1]
			switch next {
			case '\\', '"':
				b.WriteByte(next)
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(next)
			}
			i += 2
			continue
		}
		b.WriteByte(c)
		i++
	}
	return "", fmt.Errorf("unterminated string")
}
