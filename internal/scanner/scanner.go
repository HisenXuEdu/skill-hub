package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/hisen/skill-hub/internal/model"
)

// Scanner discovers skills in SkillHubDir and finds symlinks pointing to them
// under SearchRoot and ExtraDirs.
//
// 字段是导出的以便保持已有 main.go 里 sc.SkillHubDir 等读取代码不变；
// 修改字段必须走 UpdateRoots（带锁），并发读由 RLock 保护。
type Scanner struct {
	mu sync.RWMutex

	SkillHubDir string   // absolute path to the skills directory
	SearchRoot  string   // root directory to search for project-level symlinks
	ExtraDirs   []string // additional directories to scan for symlinks (e.g. global ~/.codebuddy/skills)
}

// snapshot 拿一份当前字段的只读副本，避免持锁过久。
func (s *Scanner) snapshot() (string, string, []string) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	extras := make([]string, len(s.ExtraDirs))
	copy(extras, s.ExtraDirs)
	return s.SkillHubDir, s.SearchRoot, extras
}

// UpdateRoots 原子地切换 skills/search 目录以及 extra(global) 目录。
// 会先做和 New 一样的校验 (Abs + EvalSymlinks + 存在性)，
// 校验失败时不会动 Scanner 任何字段。
//
// extraDirs 容忍单个不存在/无法解析的项（直接跳过），整体调用仍然成功；
// 这跟 New 的行为保持一致——用户可能装了一堆候选，按存在的来。
func (s *Scanner) UpdateRoots(skillHubDir, searchRoot string, extraDirs ...string) error {
	hub, err := resolveDir(skillHubDir, "skill-hub")
	if err != nil {
		return err
	}
	root, err := resolveDir(searchRoot, "search root")
	if err != nil {
		return err
	}

	resolved := resolveExtraDirs(extraDirs)

	s.mu.Lock()
	s.SkillHubDir = hub
	s.SearchRoot = root
	s.ExtraDirs = resolved
	s.mu.Unlock()
	return nil
}

// New creates a Scanner with resolved absolute paths.
// Paths are resolved via EvalSymlinks to handle macOS /tmp → /private/tmp etc.
// 如果传入路径不存在，会返回友好的错误（包含原始路径），方便用户用 -skills/-search
// 指定到正确位置，而不是暴露底层 lstat 错误。
func New(skillHubDir, searchRoot string, extraDirs ...string) (*Scanner, error) {
	hub, err := resolveDir(skillHubDir, "skill-hub")
	if err != nil {
		return nil, err
	}
	root, err := resolveDir(searchRoot, "search root")
	if err != nil {
		return nil, err
	}

	var resolved = resolveExtraDirs(extraDirs)

	return &Scanner{SkillHubDir: hub, SearchRoot: root, ExtraDirs: resolved}, nil
}

// resolveExtraDirs 把一组候选 extra 目录解析为绝对+EvalSymlinks 后的列表。
// 单个无法解析/不存在的项静默跳过，保持和原 New 行为一致。
func resolveExtraDirs(extraDirs []string) []string {
	if len(extraDirs) == 0 {
		return nil
	}
	resolved := make([]string, 0, len(extraDirs))
	seen := make(map[string]struct{}, len(extraDirs))
	for _, d := range extraDirs {
		abs, err := filepath.Abs(d)
		if err != nil {
			continue
		}
		if _, err := os.Stat(abs); err != nil {
			continue
		}
		abs, err = filepath.EvalSymlinks(abs)
		if err != nil {
			continue
		}
		if _, dup := seen[abs]; dup {
			continue
		}
		seen[abs] = struct{}{}
		resolved = append(resolved, abs)
	}
	return resolved
}

// resolveDir 把路径变成绝对路径并 EvalSymlinks，统一在目录不存在时给出友好错误。
func resolveDir(p, label string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("%s dir is empty", label)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", fmt.Errorf("resolving %s dir %q: %w", label, p, err)
	}
	if _, err := os.Stat(abs); err != nil {
		if os.IsNotExist(err) {
			return "", fmt.Errorf("%s dir %q does not exist", label, abs)
		}
		return "", fmt.Errorf("checking %s dir %q: %w", label, abs, err)
	}
	resolved, err := filepath.EvalSymlinks(abs)
	if err != nil {
		return "", fmt.Errorf("eval %s dir %q: %w", label, abs, err)
	}
	return resolved, nil
}

// Scan discovers all skills and their bindings.
func (s *Scanner) Scan() ([]model.Skill, error) {
	// Step 1: read skill-hub subdirectories → build skill list
	skills, err := s.discoverSkills()
	if err != nil {
		return nil, fmt.Errorf("discovering skills: %w", err)
	}
	if len(skills) == 0 {
		return skills, nil
	}

	// Step 2: walk SearchRoot, find all symlinks pointing into skill-hub
	bindings, err := s.findBindings()
	if err != nil {
		return nil, fmt.Errorf("finding bindings: %w", err)
	}

	// Step 3: attach bindings to skills
	skillMap := make(map[string]int, len(skills)) // skill path → index
	for i := range skills {
		skillMap[skills[i].Path] = i
	}
	for _, b := range bindings {
		if idx, ok := skillMap[b.targetPath]; ok {
			skills[idx].Bindings = append(skills[idx].Bindings, b.binding)
		}
	}

	return skills, nil
}

// DiscoverSkills returns all skills found in SkillHubDir (public wrapper).
func (s *Scanner) DiscoverSkills() ([]model.Skill, error) {
	return s.discoverSkills()
}

// AddBinding creates a symlink for skillName directly inside projectDir.
// projectDir 必须存在；目标文件名取 skillName。
// 如果同名 symlink/路径已经存在，会返回错误而不是覆盖。
func (s *Scanner) AddBinding(skillName, projectDir string) (string, error) {
	hub, _, _ := s.snapshot()
	skillPath := filepath.Join(hub, skillName)
	if _, err := os.Stat(skillPath); err != nil {
		return "", fmt.Errorf("skill %q not found in skill-hub: %w", skillName, err)
	}

	if info, err := os.Stat(projectDir); err != nil {
		return "", fmt.Errorf("project dir %q: %w", projectDir, err)
	} else if !info.IsDir() {
		return "", fmt.Errorf("project dir %q is not a directory", projectDir)
	}

	linkPath := filepath.Join(projectDir, skillName)
	if info, err := os.Lstat(linkPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return linkPath, fmt.Errorf("binding already exists: %s", linkPath)
		}
		return linkPath, fmt.Errorf("path already exists and is not a symlink: %s", linkPath)
	}

	if err := os.Symlink(skillPath, linkPath); err != nil {
		return linkPath, fmt.Errorf("creating symlink: %w", err)
	}
	return linkPath, nil
}

// RemoveBinding deletes the symlink at the given path.
// It verifies the path is actually a symlink before removing.
func (s *Scanner) RemoveBinding(symlinkPath string) error {
	abs, err := filepath.Abs(symlinkPath)
	if err != nil {
		return fmt.Errorf("resolving path: %w", err)
	}

	info, err := os.Lstat(abs)
	if err != nil {
		return fmt.Errorf("stat symlink: %w", err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		return fmt.Errorf("%q is not a symlink", abs)
	}

	hub, _, _ := s.snapshot()
	// Verify the symlink points into skill-hub
	target, err := filepath.EvalSymlinks(abs)
	if err != nil {
		// Even if we can't resolve, still allow removal if it's a dangling symlink
		return os.Remove(abs)
	}
	if !strings.HasPrefix(target, hub+string(filepath.Separator)) && target != hub {
		return fmt.Errorf("symlink %q does not point into skill-hub", abs)
	}

	return os.Remove(abs)
}

// discoverSkills reads subdirectories of SkillHubDir; each subdirectory is a skill.
func (s *Scanner) discoverSkills() ([]model.Skill, error) {
	hub, _, _ := s.snapshot()
	entries, err := os.ReadDir(hub)
	if err != nil {
		return nil, err
	}

	var skills []model.Skill
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		skillPath := filepath.Join(hub, entry.Name())
		files, _ := listFiles(skillPath)

		var modTime time.Time
		if info, err := os.Stat(skillPath); err == nil {
			modTime = info.ModTime()
		}

		skills = append(skills, model.Skill{
			Name:     entry.Name(),
			Path:     skillPath,
			Files:    files,
			ModTime:  modTime,
			Bindings: []model.Binding{},
		})
	}
	return skills, nil
}

// resolvedBinding pairs a binding with its resolved target path for matching.
type resolvedBinding struct {
	targetPath string
	binding    model.Binding
}

// skillsDirs are the known subdirectory paths (relative to project root)
// where skill symlinks are placed.
var skillsDirs = []string{
	filepath.Join(".claude", "skills"),
	filepath.Join(".codebuddy", "skills"),
}

// findBindings scans each project under SearchRoot for skill symlinks,
// and also scans ExtraDirs (e.g. global ~/.codebuddy/skills).
// For projects it looks at: <project>/.claude/skills/* and <project>/.codebuddy/skills/*
func (s *Scanner) findBindings() ([]resolvedBinding, error) {
	hub, root, extras := s.snapshot()

	var results []resolvedBinding

	// 1. Scan project-level bindings under SearchRoot
	projects, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}

	for _, proj := range projects {
		if !proj.IsDir() || strings.HasPrefix(proj.Name(), ".") {
			continue
		}
		projPath := filepath.Join(root, proj.Name())

		// Skip skills directory itself
		if projPath == hub {
			continue
		}

		for _, sd := range skillsDirs {
			dir := filepath.Join(projPath, sd)
			found := s.scanDir(dir, proj.Name(), projPath)
			results = append(results, found...)
		}

		// 项目根目录直接放置的 skill symlink（新版 `skill-hub add` 行为）
		rootFound := s.scanDir(projPath, proj.Name(), projPath)
		results = append(results, rootFound...)
	}

	// 2. Scan extra directories (e.g. global ~/.codebuddy/skills)
	for _, extraDir := range extras {
		name := filepath.Base(filepath.Dir(extraDir)) // e.g. ".codebuddy" from ~/.codebuddy/skills
		projectPath := filepath.Dir(filepath.Dir(extraDir)) // e.g. ~ from ~/.codebuddy/skills
		label := "~/" + name + "/skills (global)"
		found := s.scanDir(extraDir, label, projectPath)
		results = append(results, found...)
	}

	return results, nil
}

// scanDir scans a single directory for symlinks pointing into SkillHubDir.
func (s *Scanner) scanDir(dir, projectName, projectPath string) []resolvedBinding {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}

	hub, _, _ := s.snapshot()

	var results []resolvedBinding
	for _, entry := range entries {
		linkPath := filepath.Join(dir, entry.Name())

		info, err := os.Lstat(linkPath)
		if err != nil || info.Mode()&os.ModeSymlink == 0 {
			continue
		}

		target, err := filepath.EvalSymlinks(linkPath)
		if err != nil {
			continue
		}

		if !strings.HasPrefix(target, hub+string(filepath.Separator)) {
			continue
		}

		results = append(results, resolvedBinding{
			targetPath: target,
			binding: model.Binding{
				ProjectName: projectName,
				ProjectPath: projectPath,
				SymlinkPath: linkPath,
			},
		})
	}
	return results
}

// listFiles returns names of non-hidden files in a directory (non-recursive).
func listFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			files = append(files, e.Name())
		}
	}
	return files, nil
}
