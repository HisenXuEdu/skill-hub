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
		log.Fatalf("preparing skills dir %q: %v\nhint: run `skill-hub config init --all` to reconfigure", skillsDir, err)
	}
	// search 根目录若不存在，给明确提示
	if _, err := os.Stat(searchRoot); err != nil {
		log.Fatalf("search root %q does not exist: %v\nhint: run `skill-hub config init --all` to reconfigure", searchRoot, err)
	}

	sc, err := scanner.New(skillsDir, searchRoot, globalDirs...)
	if err != nil {
		log.Fatalf("failed to create scanner: %v", err)
	}

	// Subcommand dispatch
	if len(args) > 0 {
		switch args[0] {
		case "ls", "list":
			// `ls` 是首选名（与 unix 习惯一致）；`list` 保留为别名，
			// 避免老用户脚本 / muscle memory 一夜失效。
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
		case "completion":
			cmdCompletion(args[1:])
			return
		case "__skills":
			// 隐藏子命令：每行一个 skill 名，专供 shell 补全脚本调用。
			// 保持输出 100% 机器可读（无表头、无颜色、无前缀），
			// 这样补全脚本可以直接 mapfile / IFS=$'\n' 读入。
			cmdSkillNames(sc)
			return
		default:
			fmt.Fprintf(os.Stderr, "unknown command %q\n\nAvailable commands: ls, add, pull, push, config, completion\n", args[0])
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
//  5. 兜底默认（仅非交互场景）：~/go/src/skills、$HOME；global_dirs 默认 [defaultGlobal]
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

	// 是否需要回写配置：只有当配置文件原本缺这两个值（首次 / `init` 之后）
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
				skills = filepath.Join(home, "go", "src", "skills")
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
// /dev/null（例如 launcher 脚本里的 `skill-hub ls >/dev/null` 触发首次
// setup）用户也仍能看到提问，不会出现"卡住没反应"的错觉。
func promptPaths(home, haveSkills, haveSearch string) (string, string, error) {
	fmt.Fprintln(os.Stderr, "First-time setup: please provide two paths (press Enter to accept the suggested default).")

	// skills 默认建议: ~/go/src/skills
	// 历史候选 (~/skills, ~/.codebuddy/skills) 仍按"已存在优先"考虑，
	// 这样老用户重新走交互配置时不会被默认值冲走他原来的目录；
	// 但如果都不存在，统一兜底到 ~/go/src/skills（不再用 ~/.codebuddy/skills）。
	suggestSkills := pickFirstExisting(
		filepath.Join(home, "go", "src", "skills"),
		filepath.Join(home, "skills"),
		filepath.Join(home, ".codebuddy", "skills"),
	)
	if suggestSkills == "" {
		suggestSkills = filepath.Join(home, "go", "src", "skills")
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

// cmdConfig 实现 `skill-hub config [show|path|set|init]` 子命令。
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

	case "path":
		// 仅打印配置文件路径，便于脚本里 `cat $(skill-hub config path)`
		fmt.Println(path)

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
		// 强制"重新初始化"：先把配置文件里的 skills_dir / search_root 清空，
		// （`--all` 时连 global_dirs 一起清）
		// 然后让 resolvePaths 走交互式提问（终端环境）或非交互兜底（脚本环境），
		// 最后把结果写回配置文件。
		//
		// 设计目标：launcher 脚本的"首次 setup"专用入口——
		//   - stdout 不输出任何无关内容（调用方可以放心重定向）
		//   - 提示 / 进度信息全走 stderr，确保即便 stdout 重定向了用户也能看见
		//   - 不会去扫 skills 目录、不会启动 server
		all := false
		for _, a := range args[1:] {
			switch a {
			case "--all", "-a":
				all = true
			default:
				fmt.Fprintf(os.Stderr, "unknown flag for `config init`: %q\n", a)
				fmt.Fprintln(os.Stderr, "usage: skill-hub config init [--all]")
				os.Exit(1)
			}
		}
		if cfg, err := config.Load(path); err == nil {
			changed := false
			if cfg.SkillsDir != "" {
				cfg.SkillsDir = ""
				changed = true
			}
			if cfg.SearchRoot != "" {
				cfg.SearchRoot = ""
				changed = true
			}
			if all && cfg.GlobalDirs != "" {
				cfg.GlobalDirs = ""
				changed = true
			}
			if changed {
				if err := config.Save(path, cfg); err != nil {
					fmt.Fprintf(os.Stderr, "skill-hub: warning: cannot clear existing config: %v\n", err)
				}
			}
		}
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
		fmt.Fprintln(os.Stderr, "  skill-hub config init [--all]            # 重置 skills_dir/search_root（--all 连 global_dirs 一起清）并重新解析")
		fmt.Fprintln(os.Stderr, "  skill-hub config set <key> <value>       # 修改某个键")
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
	cmd := exec.Command("git", args...) // NOCA:yunding/go/command-injection(设计如此)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("git %s: %v", strings.Join(args, " "), err)
	}
}

// cmdSkillNames 把当前可见的 skill 名按"每行一个"打印到 stdout。
//
// 与 `list` 的区别：list 是给人看的（含表头/序号/时间戳），
// __skills 是给补全脚本读的，必须保持纯净。
func cmdSkillNames(sc *scanner.Scanner) {
	skills, err := sc.DiscoverSkills()
	if err != nil {
		// 不要把错误打到 stdout 污染补全，写 stderr 即可
		fmt.Fprintln(os.Stderr, err)
		return
	}
	sort.SliceStable(skills, func(i, j int) bool { return skills[i].Name < skills[j].Name })
	for _, s := range skills {
		fmt.Println(s.Name)
	}
}

// cmdCompletion 输出指定 shell 的 tab 补全脚本。
//
// 用法：
//
//	skill-hub completion bash
//	skill-hub completion zsh
//	skill-hub completion fish
//
// 脚本运行时反过来调用 `skill-hub __skills` 获取最新 skill 名列表，
// 因此用户切换 skills_dir / 增删 skill 不需要重新生成补全脚本。
func cmdCompletion(args []string) {
	shell := ""
	if len(args) > 0 {
		shell = args[0]
	}
	switch shell {
	case "bash":
		fmt.Print(bashCompletionScript)
	case "zsh":
		fmt.Print(zshCompletionScript)
	case "fish":
		fmt.Print(fishCompletionScript)
	case "", "-h", "--help":
		fmt.Fprintln(os.Stderr, "Usage: skill-hub completion <bash|zsh|fish>")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "Examples:")
		fmt.Fprintln(os.Stderr, "  # Bash — 一次性加载到当前 shell:")
		fmt.Fprintln(os.Stderr, "  source <(skill-hub completion bash)")
		fmt.Fprintln(os.Stderr, "  # 持久化（用户级）:")
		fmt.Fprintln(os.Stderr, "  skill-hub completion bash > ~/.local/share/bash-completion/completions/skill-hub")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "  # Zsh — 一次性:")
		fmt.Fprintln(os.Stderr, "  source <(skill-hub completion zsh)")
		fmt.Fprintln(os.Stderr, "  # 持久化（确保 ~/.zsh/completions 在 $fpath 中）:")
		fmt.Fprintln(os.Stderr, "  skill-hub completion zsh > ~/.zsh/completions/_skill-hub")
		fmt.Fprintln(os.Stderr, "")
		fmt.Fprintln(os.Stderr, "  # Fish:")
		fmt.Fprintln(os.Stderr, "  skill-hub completion fish > ~/.config/fish/completions/skill-hub.fish")
		if shell == "" {
			os.Exit(1)
		}
	default:
		fmt.Fprintf(os.Stderr, "unsupported shell %q (supported: bash, zsh, fish)\n", shell)
		os.Exit(1)
	}
}

// ────────────────────────────────────────────────────────────────────────────
// 补全脚本。所有脚本都使用 `skill-hub __skills` 动态获取 skill 名，
// 这样即使后续新增 skill 也无需重生成补全脚本。
//
// 为什么用 plain `skill-hub`（而不是 BIN）：被补全的命令就是用户实际敲下的
// 那个名字，无论它来自 PATH 中的 symlink 还是手动安装；补全脚本里直接复用
// 它能跟随用户的别名/重命名（`./install.sh --name sh`）。
// ────────────────────────────────────────────────────────────────────────────

// 顶层"动词"——既包含 launcher 自有命令，也包含真二进制的子命令。
// 因为补全脚本同时服务这两层（launcher 把未识别的词透传给二进制），
// 把它们合并在一处对用户来说就是"按 tab 看到的可用命令"。
//
//nolint:gochecknoglobals
const bashCompletionScript = `# bash completion for skill-hub  -*- shell-script -*-
#
# 安装方式（任选其一）：
#   - 一次性：source <(skill-hub completion bash)
#   - 持久化：skill-hub completion bash > ~/.local/share/bash-completion/completions/skill-hub
#
# 设计：第一个词补"动词"，之后按动词进入子状态机。
#   add <skill> [project-dir]   skill 列表实时来自 ` + "`" + `skill-hub __skills` + "`" + `
#   config <show|path|set|init>
#   config set <skills_dir|search_root|global_dirs> <path>
#   completion <bash|zsh|fish>

_skill_hub_complete() {
  local cur prev words cword
  _get_comp_words_by_ref -n : cur prev words cword 2>/dev/null || {
    # 老 bash 没有 _get_comp_words_by_ref，手动取
    cur="${COMP_WORDS[COMP_CWORD]}"
    prev="${COMP_WORDS[COMP_CWORD-1]}"
    words=("${COMP_WORDS[@]}")
    cword=$COMP_CWORD
  }

  # 顶层动词集合
  local verbs="ls list add pull push config completion --status --stop --log --rebuild --help -h"
  # 启动 Web 时可用的 flag（位于命令前）
  local flags="-skills -search -global -config -port"

  # 取出第一个非 flag 的"动词"，决定后续补全策略
  local i verb=""
  for ((i=1; i<cword; i++)); do
    case "${words[i]}" in
      -*) continue ;;
      *)  verb="${words[i]}"; break ;;
    esac
  done

  # 当前正在打的就是第一个动词
  if [[ -z "$verb" ]]; then
    if [[ "$cur" == -* ]]; then
      COMPREPLY=( $(compgen -W "$flags --help -h" -- "$cur") )
    else
      COMPREPLY=( $(compgen -W "$verbs" -- "$cur") )
    fi
    return 0
  fi

  case "$verb" in
    add)
      # 第一参数：skill 名；第二参数：目录
      # 计算"在 add 之后已经填了几个参数"
      local after=0 j
      for ((j=i+1; j<cword; j++)); do
        [[ "${words[j]}" == -* ]] && continue
        after=$((after+1))
      done
      case "$after" in
        0)
          local skills
          skills="$(skill-hub __skills 2>/dev/null)"
          COMPREPLY=( $(compgen -W "$skills" -- "$cur") )
          ;;
        1)
          # 项目目录
          _filedir -d
          ;;
        *) COMPREPLY=() ;;
      esac
      ;;
    config)
      local sub=""
      local j
      for ((j=i+1; j<cword; j++)); do
        case "${words[j]}" in
          -*) continue ;;
          *)  sub="${words[j]}"; break ;;
        esac
      done
      if [[ -z "$sub" ]]; then
        COMPREPLY=( $(compgen -W "show path set init" -- "$cur") )
        return 0
      fi
      case "$sub" in
        set)
          # 找到 set 之后的位置
          local after=0 k
          for ((k=j+1; k<cword; k++)); do
            [[ "${words[k]}" == -* ]] && continue
            after=$((after+1))
          done
          case "$after" in
            0) COMPREPLY=( $(compgen -W "skills_dir search_root global_dirs" -- "$cur") ) ;;
            1) _filedir -d ;;
            *) COMPREPLY=() ;;
          esac
          ;;
        *) COMPREPLY=() ;;
      esac
      ;;
    completion)
      COMPREPLY=( $(compgen -W "bash zsh fish" -- "$cur") )
      ;;
    push)
      # push 后面是 commit message，自由文本；不补
      COMPREPLY=()
      ;;
    list|ls|pull|--status|--stop|--log|--rebuild|--help|-h)
      COMPREPLY=()
      ;;
    *)
      # 未知词：尝试再补"动词集合"或文件
      if [[ "$cur" == -* ]]; then
        COMPREPLY=( $(compgen -W "$flags" -- "$cur") )
      else
        _filedir
      fi
      ;;
  esac
}

# 注册到 skill-hub 命令；同时兼容用户用 --name 改过的别名场景：
# 用户若安装为别名（如 sh），可手动: complete -F _skill_hub_complete sh
complete -F _skill_hub_complete skill-hub
`

//nolint:gochecknoglobals
const zshCompletionScript = `#compdef skill-hub
# zsh completion for skill-hub
#
# 安装方式（任选其一）：
#   - 一次性：source <(skill-hub completion zsh)
#   - 持久化：把本文件保存为 _skill-hub 放到 $fpath 任一目录，例如：
#       mkdir -p ~/.zsh/completions
#       skill-hub completion zsh > ~/.zsh/completions/_skill-hub
#       # ~/.zshrc 中确保:  fpath=(~/.zsh/completions $fpath); autoload -U compinit && compinit

_skill_hub() {
  local -a verbs subcfg shells setkeys
  verbs=(
    'ls:列出 skills_dir 下所有 skill'
    'list:ls 的别名'
    'add:把 skill 软链到项目目录'
    'pull:git pull skills 仓库'
    'push:git add+commit+push skills 仓库'
    'config:查看 / 修改持久化配置'
    'completion:输出 shell 补全脚本'
    '--status:查看后台 Web 服务状态'
    '--stop:停止后台 Web 服务'
    '--log:tail 日志'
    '--rebuild:拉取最新代码并重新编译'
    '--help:显示帮助'
  )
  subcfg=(show path set init)
  shells=(bash zsh fish)
  setkeys=(skills_dir search_root global_dirs)

  local -a flags
  flags=(
    '-skills[skills 目录（覆盖配置文件）]:dir:_files -/'
    '-search[扫描项目绑定的根目录]:dir:_files -/'
    '-global[额外全局 skills 目录（逗号分隔）]:dirs'
    '-config[配置文件路径]:file:_files'
    '-port[Web UI 端口]:port'
  )

  # _arguments + 动作分发
  _arguments -C \
    "${flags[@]}" \
    '1: :->verb' \
    '*:: :->rest' \
    && return 0

  case $state in
    verb)
      _describe -t commands 'skill-hub command' verbs
      ;;
    rest)
      case $words[1] in
        add)
          if (( CURRENT == 2 )); then
            local -a skills
            # 用 (f) 按行切；2>/dev/null 防止首次启动配置错误污染补全
            skills=("${(@f)$(skill-hub __skills 2>/dev/null)}")
            _describe -t skills 'skill' skills
          elif (( CURRENT == 3 )); then
            _files -/
          fi
          ;;
        config)
          if (( CURRENT == 2 )); then
            _describe -t config 'config subcommand' subcfg
          elif [[ $words[2] == set ]]; then
            if (( CURRENT == 3 )); then
              _describe -t setkey 'config key' setkeys
            elif (( CURRENT == 4 )); then
              _files -/
            fi
          fi
          ;;
        completion)
          if (( CURRENT == 2 )); then
            _describe -t shells 'shell' shells
          fi
          ;;
        push)
          # commit message：自由文本
          ;;
        *)
          _files
          ;;
      esac
      ;;
  esac
}

# zsh 同时支持两种安装方式：
#   1) 作为 _skill-hub 文件放入 $fpath：#compdef 行让 compinit 自动绑定
#   2) source 到当前 shell：#compdef 不生效，需手动 compdef
# 末尾这行在两种场景下都是幂等的，不会重复注册。
if [[ -n $functions[compdef] ]]; then
  compdef _skill_hub skill-hub
fi
`

//nolint:gochecknoglobals
const fishCompletionScript = `# fish completion for skill-hub
#
# 安装方式：
#   skill-hub completion fish > ~/.config/fish/completions/skill-hub.fish

# 辅助：拿到 cmd 中第一个非 flag 的"动词"
function __skill_hub_verb
    set -l cmd (commandline -opc)
    for tok in $cmd[2..-1]
        switch $tok
            case '-*'
                continue
            case '*'
                echo $tok
                return 0
        end
    end
    return 1
end

function __skill_hub_after_verb_count
    set -l cmd (commandline -opc)
    set -l verb $argv[1]
    set -l seen 0 count 0
    for tok in $cmd[2..-1]
        if test $seen -eq 0
            if test "$tok" = "$verb"
                set seen 1
            end
            continue
        end
        switch $tok
            case '-*'
                continue
            case '*'
                set count (math $count + 1)
        end
    end
    echo $count
end

# 顶层动词
complete -c skill-hub -f -n "not __skill_hub_verb" -a ls     -d "List skills"
complete -c skill-hub -f -n "not __skill_hub_verb" -a list   -d "Alias of ls"
complete -c skill-hub -f -n "not __skill_hub_verb" -a add    -d "Bind skill to project"
complete -c skill-hub -f -n "not __skill_hub_verb" -a pull   -d "git pull skills repo"
complete -c skill-hub -f -n "not __skill_hub_verb" -a push   -d "git push skills repo"
complete -c skill-hub -f -n "not __skill_hub_verb" -a config -d "Manage config"
complete -c skill-hub -f -n "not __skill_hub_verb" -a completion -d "Generate shell completion"
complete -c skill-hub -f -n "not __skill_hub_verb" -a --status -d "Show server status"
complete -c skill-hub -f -n "not __skill_hub_verb" -a --stop   -d "Stop server"
complete -c skill-hub -f -n "not __skill_hub_verb" -a --log    -d "Tail server log"
complete -c skill-hub -f -n "not __skill_hub_verb" -a --rebuild -d "Pull latest code and rebuild"

# 启动 Web 用 flag（仅在还没敲动词时建议）
complete -c skill-hub -f -n "not __skill_hub_verb" -l skills -d "Skills directory" -r
complete -c skill-hub -f -n "not __skill_hub_verb" -l search -d "Search root" -r
complete -c skill-hub -f -n "not __skill_hub_verb" -l global -d "Global skills dirs"
complete -c skill-hub -f -n "not __skill_hub_verb" -l config -d "Config file path" -r
complete -c skill-hub -f -n "not __skill_hub_verb" -l port   -d "Web UI port"

# add <skill>
complete -c skill-hub -f -n "test (__skill_hub_verb) = add; and test (__skill_hub_after_verb_count add) = 0" \
    -a "(skill-hub __skills 2>/dev/null)" -d "skill"
complete -c skill-hub -F -n "test (__skill_hub_verb) = add; and test (__skill_hub_after_verb_count add) = 1"

# config <sub>
complete -c skill-hub -f -n "test (__skill_hub_verb) = config; and test (__skill_hub_after_verb_count config) = 0" \
    -a "show path set init"

# config set <key> <value>
function __skill_hub_is_config_set
    set -l cmd (commandline -opc)
    set -l verb (__skill_hub_verb) ; or return 1
    test "$verb" = "config" ; or return 1
    contains -- "set" $cmd ; or return 1
    return 0
end
complete -c skill-hub -f -n "__skill_hub_is_config_set" -a "skills_dir search_root global_dirs"

# completion <shell>
complete -c skill-hub -f -n "test (__skill_hub_verb) = completion" -a "bash zsh fish"
`
