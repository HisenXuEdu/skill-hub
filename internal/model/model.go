package model

import "time"

// Skill represents a single skill directory inside skill-hub.
type Skill struct {
	Name     string    `json:"name"`     // directory name
	Path     string    `json:"path"`     // absolute path
	Files    []string  `json:"files"`    // files inside the skill directory
	ModTime  time.Time `json:"mod_time"` // last-modified time of the skill directory
	Bindings []Binding `json:"bindings"` // projects that reference this skill via symlink
}

// Binding represents a symlink from a project to a skill.
type Binding struct {
	ProjectName string `json:"project_name"` // project directory name
	ProjectPath string `json:"project_path"` // project root absolute path
	SymlinkPath string `json:"symlink_path"` // symlink absolute path
}
