package scanner

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/hisen/skill-hub/internal/model"
)

// Scanner discovers skills in SkillHubDir and finds symlinks pointing to them
// under SearchRoot and ExtraDirs.
type Scanner struct {
	SkillHubDir string   // absolute path to the skills directory
	SearchRoot  string   // root directory to search for project-level symlinks
	ExtraDirs   []string // additional directories to scan for symlinks (e.g. global ~/.codebuddy/skills)
}

// New creates a Scanner with resolved absolute paths.
// Paths are resolved via EvalSymlinks to handle macOS /tmp → /private/tmp etc.
func New(skillHubDir, searchRoot string, extraDirs ...string) (*Scanner, error) {
	hub, err := filepath.Abs(skillHubDir)
	if err != nil {
		return nil, fmt.Errorf("resolving skill-hub dir: %w", err)
	}
	hub, err = filepath.EvalSymlinks(hub)
	if err != nil {
		return nil, fmt.Errorf("eval skill-hub dir: %w", err)
	}
	root, err := filepath.Abs(searchRoot)
	if err != nil {
		return nil, fmt.Errorf("resolving search root: %w", err)
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, fmt.Errorf("eval search root: %w", err)
	}

	var resolved []string
	for _, d := range extraDirs {
		abs, err := filepath.Abs(d)
		if err != nil {
			continue
		}
		abs, err = filepath.EvalSymlinks(abs)
		if err != nil {
			continue
		}
		resolved = append(resolved, abs)
	}

	return &Scanner{SkillHubDir: hub, SearchRoot: root, ExtraDirs: resolved}, nil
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

// AddBinding creates a symlink for skillName inside <projectDir>/.codebuddy/skills/.
// It creates the target directory if it does not exist and skips creation if the
// symlink already exists.
func (s *Scanner) AddBinding(skillName, projectDir string) error {
	skillPath := filepath.Join(s.SkillHubDir, skillName)
	if _, err := os.Stat(skillPath); err != nil {
		return fmt.Errorf("skill %q not found in skill-hub: %w", skillName, err)
	}

	targetDir := filepath.Join(projectDir, ".codebuddy", "skills")
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return fmt.Errorf("creating skills dir %q: %w", targetDir, err)
	}

	linkPath := filepath.Join(targetDir, skillName)
	if info, err := os.Lstat(linkPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("binding already exists: %s", linkPath)
		}
		return fmt.Errorf("path already exists and is not a symlink: %s", linkPath)
	}

	if err := os.Symlink(skillPath, linkPath); err != nil {
		return fmt.Errorf("creating symlink: %w", err)
	}
	return nil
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

	// Verify the symlink points into skill-hub
	target, err := filepath.EvalSymlinks(abs)
	if err != nil {
		// Even if we can't resolve, still allow removal if it's a dangling symlink
		return os.Remove(abs)
	}
	if !strings.HasPrefix(target, s.SkillHubDir+string(filepath.Separator)) && target != s.SkillHubDir {
		return fmt.Errorf("symlink %q does not point into skill-hub", abs)
	}

	return os.Remove(abs)
}

// discoverSkills reads subdirectories of SkillHubDir; each subdirectory is a skill.
func (s *Scanner) discoverSkills() ([]model.Skill, error) {
	entries, err := os.ReadDir(s.SkillHubDir)
	if err != nil {
		return nil, err
	}

	var skills []model.Skill
	for _, entry := range entries {
		if !entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			continue
		}

		skillPath := filepath.Join(s.SkillHubDir, entry.Name())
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
	var results []resolvedBinding

	// 1. Scan project-level bindings under SearchRoot
	projects, err := os.ReadDir(s.SearchRoot)
	if err != nil {
		return nil, err
	}

	for _, proj := range projects {
		if !proj.IsDir() || strings.HasPrefix(proj.Name(), ".") {
			continue
		}
		projPath := filepath.Join(s.SearchRoot, proj.Name())

		// Skip skills directory itself
		if projPath == s.SkillHubDir {
			continue
		}

		for _, sd := range skillsDirs {
			dir := filepath.Join(projPath, sd)
			found := s.scanDir(dir, proj.Name(), projPath)
			results = append(results, found...)
		}
	}

	// 2. Scan extra directories (e.g. global ~/.codebuddy/skills)
	for _, extraDir := range s.ExtraDirs {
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

		if !strings.HasPrefix(target, s.SkillHubDir+string(filepath.Separator)) {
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
