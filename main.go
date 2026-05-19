package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/hisen/skill-hub/internal/scanner"
	"github.com/hisen/skill-hub/internal/server"
)

func main() {
	home, _ := os.UserHomeDir()
	defaultGlobal := filepath.Join(home, ".codebuddy", "skills")

	skills := flag.String("skills", "/Users/hisen/go/src/skills", "Directory where skills are stored")
	search := flag.String("search", "/Users/hisen/go/src", "Root directory to search for symlinks in projects")
	global := flag.String("global", defaultGlobal, "Global skills directories to scan (comma-separated)")
	port := flag.Int("port", 9090, "HTTP port")
	flag.Parse()

	// Parse global dirs
	var extraDirs []string
	for _, d := range strings.Split(*global, ",") {
		d = strings.TrimSpace(d)
		if d != "" {
			extraDirs = append(extraDirs, d)
		}
	}

	sc, err := scanner.New(*skills, *search, extraDirs...)
	if err != nil {
		log.Fatalf("failed to create scanner: %v", err)
	}

	// Subcommand dispatch
	args := flag.Args()
	if len(args) > 0 {
		switch args[0] {
		case "list":
			cmdList(sc)
			return
		case "add":
			if len(args) < 2 {
				fmt.Fprintln(os.Stderr, "usage: skill-hub add <skill-name> [project-dir]")
				os.Exit(1)
			}
			skillName := args[1]
			projectDir := "."
			if len(args) >= 3 {
				projectDir = args[2]
			}
			cmdAdd(sc, skillName, projectDir)
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown command %q\n\nAvailable commands: list, add\n", args[0])
			os.Exit(1)
		}
	}

	// Default: start the web server
	fmt.Printf("Skill Hub\n")
	fmt.Printf("  skills dir:   %s\n", sc.SkillHubDir)
	fmt.Printf("  search root:  %s\n", sc.SearchRoot)
	if len(sc.ExtraDirs) > 0 {
		fmt.Printf("  global dirs:  %s\n", strings.Join(sc.ExtraDirs, ", "))
	}
	fmt.Printf("  listening on: http://localhost:%d\n\n", *port)

	srv := server.New(sc, *port)
	if err := srv.Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// cmdList prints all available skills to stdout in a tidy table:
// "#", "NAME", "MODIFIED". Sorted by modification time descending.
func cmdList(sc *scanner.Scanner) {
	skills, err := sc.DiscoverSkills()
	if err != nil {
		log.Fatalf("list: %v", err)
	}
	if len(skills) == 0 {
		fmt.Println("No skills found in", sc.SkillHubDir)
		return
	}

	// 按修改时间倒序：最新在前；时间相同按名字升序
	sort.SliceStable(skills, func(i, j int) bool {
		if !skills[i].ModTime.Equal(skills[j].ModTime) {
			return skills[i].ModTime.After(skills[j].ModTime)
		}
		return skills[i].Name < skills[j].Name
	})

	fmt.Printf("Skills in %s:\n\n", sc.SkillHubDir)

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "#\tNAME\tMODIFIED")
	fmt.Fprintln(tw, "-\t----\t--------")
	for i, sk := range skills {
		modified := "-"
		if !sk.ModTime.IsZero() {
			modified = sk.ModTime.Format("2006-01-02 15:04:05")
		}
		fmt.Fprintf(tw, "%d\t%s\t%s\n", i+1, sk.Name, modified)
	}
	_ = tw.Flush()
}

// cmdAdd creates a symlink for the named skill in <projectDir>/.codebuddy/skills/.
func cmdAdd(sc *scanner.Scanner, skillName, projectDir string) {
	abs, err := filepath.Abs(projectDir)
	if err != nil {
		log.Fatalf("add: resolving project dir: %v", err)
	}
	if err := sc.AddBinding(skillName, abs); err != nil {
		log.Fatalf("add: %v", err)
	}
	linkPath := filepath.Join(abs, ".codebuddy", "skills", skillName)
	fmt.Printf("Added skill %q → %s\n", skillName, linkPath)
}
