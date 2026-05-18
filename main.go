package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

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
