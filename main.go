package main

import (
	"bufio"
	"flag"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/hisen/skill-hub/internal/config"
	"github.com/hisen/skill-hub/internal/scanner"
	"github.com/hisen/skill-hub/internal/server"
)

// flag 的默认 sentinel：表示用户没显式传 -skills/-search，应该走"配置文件 / 环境变量 / 交互"逻辑。
const flagUnset = ""

func main() {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "."
	}

	defaultGlobal := filepath.Join(home, ".codebuddy", "skills")
	defaultConfig := config.DefaultPath()

	skillsFlag := flag.String("skills", flagUnset, "Directory where skills are stored (overrides config file)")
	searchFlag := flag.String("search", flagUnset, "Root directory to search for project bindings (overrides config file)")
	globalFlag := flag.String("global", flagUnset, "Global skills directories to scan (comma-separated; overrides config file)")
	configFlag := flag.String("config", defaultConfig, "Path to skill-hub config file")
	portFlag := flag.Int("port", 9090, "HTTP port")
	flag.Parse()

	args := flag.Args()

	// `config` 子命令需要在路径解析前就分流：它本身可能没有可用配置。
	if len(args) > 0 && args[0] == "config" {
		cmdConfig(*configFlag, args[1:], home)
		return
	}

	// 解析最终的 skills_dir / search_root / global_dirs（含必要的交互式提示并写盘）
	skillsDir, searchRoot, globalDirs, err := resolvePaths(*skillsFlag, *searchFlag, *globalFlag, *configFlag, home, defaultGlobal)
	if err != nil {
		log.Fatalf("%v", err)
	}

	// skills 目录若不存在则尝试创建，避免 EvalSymlinks 直接失败
	if err := ensureDir(skillsDir); err != nil {
		log.Fatalf("preparing skills dir %q: %v\nhint: run `skill-hub config reset` then start again to reconfigure", skillsDir, err)
	}
	// search 根目录若不存在，给明确提示
	if _, err := os.Stat(searchRoot); err != nil {
		log.Fatalf("search root %q does not exist: %v\nhint: run `skill-hub config reset` then start again to reconfigure", searchRoot, err)
	}

	sc, err := scanner.New(skillsDir, searchRoot, globalDirs...)
	if err != nil {
		log.Fatalf("failed to create scanner: %v", err)
	}

	// Subcommand dispatch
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
		case "pull":
			cmdPull(sc.SkillHubDir)
			return
		case "push":
			msg := "update skills"
			if len(args) >= 2 {
				msg = strings.Join(args[1:], " ")
			}
			cmdPush(sc.SkillHubDir, msg)
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown command %q\n\nAvailable commands: list, add, pull, push, config\n", args[0])
			os.Exit(1)
		}
	}

	// Default: start the web server
	fmt.Printf("Skill Hub\n")
	fmt.Printf("  config file:  %s\n", *configFlag)
	fmt.Printf("  skills dir:   %s\n", sc.SkillHubDir)
	fmt.Printf("  search root:  %s\n", sc.SearchRoot)
	if len(sc.ExtraDirs) > 0 {
		fmt.Printf("  global dirs:  %s\n", strings.Join(sc.ExtraDirs, ", "))
	}
	fmt.Printf("  listening on: http://localhost:%d\n\n", *portFlag)

	srv := server.New(sc, *portFlag, *configFlag)
	if err := srv.Start(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}

// resolvePaths 按优先级从高到低解析 skills_dir / search_root / global_dirs：
//
//  1. 命令行 flag (-skills / -search / -global)
//  2. 环境变量 SKILL_HUB_SKILLS / SKILL_HUB_SEARCH / SKILL_HUB_GLOBAL
//  3. 配置文件
//  4. 交互式提示（仅当 stdin 是终端时；输入后写入配置文件）
//     —— 仅对 skills_dir / search_root 提问；global_dirs 不交互，缺省即落在兜底/空。
//  5. 兜底默认（仅非交互场景）：~/.codebuddy/skills、$HOME；global_dirs 默认 [defaultGlobal]
//
// 任意来源解出的"完整两个值"都会触发一次写盘（如果与文件里的不同），
// 这样下次启动就直接走配置文件，不再提示。
//
// flagGlobal 是 -global flag 的当前值（flagUnset 表示未显式指定）；
// defaultGlobal 是该 flag 的"建议默认"，仅用于初次落盘和非交互兜底。
func resolvePaths(flagSkills, flagSearch, flagGlobal, configPath, home, defaultGlobal string) (string, string, []string, error) {
	cfg, err := config.Load(configPath)
	if err != nil {
		return "", "", nil, fmt.Errorf("load config: %w", err)
	}

	// 是否需要回写配置：只有当配置文件原本缺这两个值（首次 / reset 之后）
	// 才把这次解析出来的写回去；用户用 flag / env 临时覆盖不应污染配置。
	needSave := cfg.SkillsDir == "" || cfg.SearchRoot == ""

	skills := firstNonEmpty(flagSkills, os.Getenv("SKILL_HUB_SKILLS"), cfg.SkillsDir)
	search := firstNonEmpty(flagSearch, os.Getenv("SKILL_HUB_SEARCH"), cfg.SearchRoot)

	// 缺失项 → 尝试交互式补齐
	if skills == "" || search == "" {
		if isInteractive() {
			s1, s2, err := promptPaths(home, skills, search)
			if err != nil {
				return "", "", nil, err
			}
			if skills == "" {
				skills = s1
			}
			if search == "" {
				search = s2
			}
		} else {
			// 非交互：用 $HOME 派生的兜底，避免后台启动直接挂掉
			if skills == "" {
				skills = filepath.Join(home, ".codebuddy", "skills")
				fmt.Fprintf(os.Stderr, "skill-hub: no skills_dir configured, falling back to %s\n", skills)
				fmt.Fprintln(os.Stderr, "          run `skill-hub config` in a terminal to configure paths persistently.")
			}
			if search == "" {
				search = home
				fmt.Fprintf(os.Stderr, "skill-hub: no search_root configured, falling back to %s\n", search)
			}
		}
	}

	// 规范化绝对路径再落盘，避免相对路径写进配置带来后续歧义
	if abs, err := filepath.Abs(skills); err == nil {
		skills = abs
	}
	if abs, err := filepath.Abs(search); err == nil {
		search = abs
	}

	// ── global_dirs ───────────────────────────────────────────
	// 优先级：flag > env > config > 默认。flag/env 是 "," 分隔，config 是 ";" 分隔。
	var globals []string
	switch {
	case flagGlobal != flagUnset:
		globals = splitListAndAbs(flagGlobal, ",")
	case os.Getenv("SKILL_HUB_GLOBAL") != "":
		globals = splitListAndAbs(os.Getenv("SKILL_HUB_GLOBAL"), ",")
	case cfg.GlobalDirs != "":
		globals = splitListAndAbs(cfg.GlobalDirs, ";")
	default:
		// 与历史行为兼容：默认带上 ~/.codebuddy/skills
		if defaultGlobal != "" {
			globals = []string{absOrSelf(defaultGlobal)}
		}
	}

	// 若配置文件原本缺字段、现在补齐了 → 回写一次
	if needSave {
		newCfg := config.Config{
			SkillsDir:  skills,
			SearchRoot: search,
			GlobalDirs: cfg.GlobalDirs, // 保留原值，避免把"默认 globals"写进文件
		}
		// 首次落盘时如果 config 里 globals 为空，就把当前生效的 globals 写一份
		// （仅当来源不是 flag/env 临时覆盖；最简判断：cfg.GlobalDirs 空且 flag/env 都没用）
		if cfg.GlobalDirs == "" && flagGlobal == flagUnset && os.Getenv("SKILL_HUB_GLOBAL") == "" {
			newCfg.SetGlobalDirs(globals)
		}
		if newCfg != cfg {
			if err := config.Save(configPath, newCfg); err != nil {
				// 写不成不致命（比如只读 FS），仅警告
				fmt.Fprintf(os.Stderr, "skill-hub: warning: failed to save config to %s: %v\n", configPath, err)
			} else {
				fmt.Fprintf(os.Stderr, "skill-hub: saved config to %s\n", configPath)
			}
		}
	}

	return skills, search, globals, nil
}

// splitListAndAbs 用指定分隔符切分字符串，去空 / Trim / 转绝对路径。
func splitListAndAbs(s, sep string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, sep)
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		out = append(out, absOrSelf(p))
	}
	return out
}

// absOrSelf 返回绝对路径，失败则返回原值。
func absOrSelf(p string) string {
	if abs, err := filepath.Abs(p); err == nil {
		return abs
	}
	return p
}

// promptPaths 在终端里向用户索要两个路径，按回车使用建议的默认值。
// 已经从其它来源拿到的字段会跳过提问。
//
// 注意：所有提示性输出都打到 stderr，这样调用方即使把 stdout 重定向到
// /dev/null（例如 launcher 脚本里的 `skill-hub list >/dev/null` 触发首次
// setup）用户也仍能看到提问，不会出现"卡住没反应"的错觉。
func promptPaths(home, haveSkills, haveSearch string) (string, string, error) {
	fmt.Fprintln(os.Stderr, "First-time setup: please provide two paths (press Enter to accept the suggested default).")

	suggestSkills := pickFirstExisting(
		filepath.Join(home, "go", "src", "skills"),
		filepath.Join(home, "skills"),
		filepath.Join(home, ".codebuddy", "skills"),
	)
	if suggestSkills == "" {
		suggestSkills = filepath.Join(home, ".codebuddy", "skills")
	}
	suggestSearch := pickFirstExisting(
		filepath.Join(home, "go", "src"),
		filepath.Join(home, "projects"),
		home,
	)
	if suggestSearch == "" {
		suggestSearch = home
	}

	reader := bufio.NewReader(os.Stdin)

	skills := haveSkills
	if skills == "" {
		v, err := promptOne(reader, "Skills directory (where individual skill folders live)", suggestSkills)
		if err != nil {
			return "", "", err
		}
		skills = v
	}
	search := haveSearch
	if search == "" {
		v, err := promptOne(reader, "Search root (parent dir whose subdirs are scanned for project bindings)", suggestSearch)
		if err != nil {
			return "", "", err
		}
		search = v
	}
	return skills, search, nil
}

func promptOne(r *bufio.Reader, label, def string) (string, error) {
	for {
		// 提问写到 stderr，避免调用者重定向 stdout 时把 prompt 吞掉
		fmt.Fprintf(os.Stderr, "  %s\n    [%s]: ", label, def)
		line, err := r.ReadString('\n')
		if err != nil {
			// EOF 等同于直接接受默认值
			if line == "" {
				return def, nil
			}
		}
		line = strings.TrimSpace(line)
		if line == "" {
			return def, nil
		}
		// 支持 ~ 展开
		if strings.HasPrefix(line, "~") {
			if home, herr := os.UserHomeDir(); herr == nil {
				line = home + line[1:]
			}
		}
		if abs, aerr := filepath.Abs(line); aerr == nil {
			line = abs
		}
		return line, nil
	}
}

// cmdConfig 实现 `skill-hub config [show|reset|set ...]` 子命令。
func cmdConfig(path string, args []string, home string) {
	sub := "show"
	if len(args) > 0 {
		sub = args[0]
	}

	switch sub {
	case "show":
		cfg, err := config.Load(path)
		if err != nil {
			log.Fatalf("config: %v", err)
		}
		fmt.Printf("config file: %s\n", path)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			fmt.Println("(file does not exist yet — run `skill-hub` interactively to create it)")
		}
		fmt.Printf("  skills_dir  = %q\n", cfg.SkillsDir)
		fmt.Printf("  search_root = %q\n", cfg.SearchRoot)
		fmt.Printf("  global_dirs = %q\n", cfg.GlobalDirs)

	case "reset":
		if err := os.Remove(path); err != nil {
			if os.IsNotExist(err) {
				fmt.Printf("config file %s does not exist, nothing to remove\n", path)
				return
			}
			log.Fatalf("config reset: %v", err)
		}
		fmt.Printf("removed %s\n", path)
		fmt.Println("next start will prompt for paths again")

	case "set":
		if len(args) < 3 {
			fmt.Fprintln(os.Stderr, "usage: skill-hub config set <skills_dir|search_root> <path>")
			os.Exit(1)
		}
		key, val := args[1], args[2]
		if strings.HasPrefix(val, "~") {
			val = home + val[1:]
		}
		if abs, err := filepath.Abs(val); err == nil {
			val = abs
		}
		cfg, err := config.Load(path)
		if err != nil {
			log.Fatalf("config set: %v", err)
		}
		switch key {
		case "skills_dir":
			cfg.SkillsDir = val
		case "search_root":
			cfg.SearchRoot = val
		case "global_dirs":
			// `set global_dirs` 接收 ',' 或 ';' 分隔的多路径；
			// 内部统一存为 ';' 分隔。空值用来清空列表。
			if val == "" {
				cfg.SetGlobalDirs(nil)
			} else {
				// 同时支持 , 和 ; 两种分隔符，方便复制粘贴
				parts := strings.FieldsFunc(args[2], func(r rune) bool { return r == ',' || r == ';' })
				for i := range parts {
					parts[i] = strings.TrimSpace(parts[i])
					if strings.HasPrefix(parts[i], "~") {
						parts[i] = home + parts[i][1:]
					}
					if abs, err := filepath.Abs(parts[i]); err == nil {
						parts[i] = abs
					}
				}
				cfg.SetGlobalDirs(parts)
			}
		default:
			fmt.Fprintf(os.Stderr, "unknown key %q (allowed: skills_dir, search_root, global_dirs)\n", key)
			os.Exit(1)
		}
		if err := config.Save(path, cfg); err != nil {
			log.Fatalf("config set: %v", err)
		}
		fmt.Printf("updated %s: %s = %q\n", path, key, val)

	case "init":
		// 仅触发 resolvePaths（含必要的交互式提示）并落盘。
		// 设计目标：launcher 脚本的"首次 setup"专用入口——
		//   - stdout 不输出任何无关内容（调用方可以放心重定向）
		//   - 提示 / 进度信息全走 stderr，确保即便 stdout 重定向了用户也能看见
		//   - 不会去扫 skills 目录、不会启动 server
		defaultGlobal := filepath.Join(home, ".codebuddy", "skills")
		skills, search, globals, err := resolvePaths(flagUnset, flagUnset, flagUnset, path, home, defaultGlobal)
		if err != nil {
			log.Fatalf("config init: %v", err)
		}
		fmt.Fprintf(os.Stderr, "skill-hub: skills_dir  = %s\n", skills)
		fmt.Fprintf(os.Stderr, "skill-hub: search_root = %s\n", search)
		if len(globals) > 0 {
			fmt.Fprintf(os.Stderr, "skill-hub: global_dirs = %s\n", strings.Join(globals, ";"))
		}

	default:
		fmt.Fprintf(os.Stderr, "unknown config subcommand %q\n\nUsage:\n", sub)
		fmt.Fprintln(os.Stderr, "  skill-hub config [show]                  # 显示当前配置")
		fmt.Fprintln(os.Stderr, "  skill-hub config path                    # 打印配置文件路径")
		fmt.Fprintln(os.Stderr, "  skill-hub config init                    # 触发首次交互式 setup（写入配置文件）")
		fmt.Fprintln(os.Stderr, "  skill-hub config set <key> <value>       # 修改某个键")
		fmt.Fprintln(os.Stderr, "  skill-hub config reset                   # 删除配置文件")
		os.Exit(1)
	}
}

// cmdList prints all available skills to stdout in a tidy table.
func cmdList(sc *scanner.Scanner) {
	skills, err := sc.DiscoverSkills()
	if err != nil {
		log.Fatalf("list: %v", err)
	}
	if len(skills) == 0 {
		fmt.Println("No skills found in", sc.SkillHubDir)
		return
	}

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

// cmdAdd creates a symlink for the named skill directly inside projectDir.
func cmdAdd(sc *scanner.Scanner, skillName, projectDir string) {
	abs, err := filepath.Abs(projectDir)
	if err != nil {
		log.Fatalf("add: resolving project dir: %v", err)
	}
	linkPath, err := sc.AddBinding(skillName, abs)
	if err != nil {
		log.Fatalf("add: %v", err)
	}
	fmt.Printf("Added skill %q → %s\n", skillName, linkPath)
}

// pickFirstExisting 返回候选路径中第一个存在的目录；空字符串会被跳过。
func pickFirstExisting(candidates ...string) string {
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if info, err := os.Stat(c); err == nil && info.IsDir() {
			return c
		}
	}
	return ""
}

// firstNonEmpty 返回参数中第一个非空字符串。
func firstNonEmpty(vs ...string) string {
	for _, v := range vs {
		if v != "" {
			return v
		}
	}
	return ""
}

// ensureDir 确保目录存在；不存在则创建（含父目录）。
func ensureDir(path string) error {
	if path == "" {
		return fmt.Errorf("empty path")
	}
	if info, err := os.Stat(path); err == nil {
		if !info.IsDir() {
			return fmt.Errorf("%s exists but is not a directory", path)
		}
		return nil
	}
	return os.MkdirAll(path, 0o755)
}

// isInteractive 判断 stdin/stdout 是不是终端，用于决定要不要弹交互提示。
// 不依赖外部库：判断 ModeCharDevice 是 tty 的标准技巧（管道 / nohup 重定向后这位就是 0）。
func isInteractive() bool {
	if fi, err := os.Stdin.Stat(); err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		return false
	}
	if fi, err := os.Stdout.Stat(); err != nil || (fi.Mode()&os.ModeCharDevice) == 0 {
		return false
	}
	return true
}

// cmdPull runs `git pull` in the skills directory.
func cmdPull(skillsDir string) {
	fmt.Printf("pulling skills repo: %s\n", skillsDir)
	runGit(skillsDir, "pull")
}

// cmdPush stages all changes, commits, and pushes the skills directory.
func cmdPush(skillsDir, msg string) {
	fmt.Printf("pushing skills repo: %s\n", skillsDir)
	runGit(skillsDir, "add", "-A")
	// Check if there's anything to commit
	cmd := exec.Command("git", "diff", "--cached", "--quiet")
	cmd.Dir = skillsDir
	if err := cmd.Run(); err == nil {
		fmt.Println("nothing to commit, working tree clean")
		return
	}
	runGit(skillsDir, "commit", "-m", msg)
	runGit(skillsDir, "push")
}

// runGit executes a git command in the given directory, streaming output to stdout/stderr.
func runGit(dir string, args ...string) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
}
