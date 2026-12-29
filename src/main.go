package main

import (
	"bufio"
	"errors"
	"fmt"
	"math"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

var version = "0.6.2"

var (
	reset = "\033[0m"
	bold  = "\033[1m"
	dim   = "\033[2m"
)

type progressState struct {
	phase       string
	percent     float64
	message     string
	packageName string
	itemCurrent int
	itemTotal   int
	requested   []string
	ticks       int
}

var fileCountRE = regexp.MustCompile(`(?i)(?:file|item)\s+(\d+)\s+of\s+(\d+)`)

func main() {
	firstRun := initializeAquaConfig()
	updatePanelWidth()
	if firstRun {
		showWelcome()
	}
	if len(os.Args) < 2 {
		printHelp()
		return
	}

	cmd := strings.ToLower(os.Args[1])
	args := os.Args[2:]

	switch cmd {
	case "help", "--help", "-h":
		printHelp()
	case "version", "--version", "-v":
		fmt.Printf("%sAqua%s %s — Percent Linux package manager\n", cyan, reset, version)
	case "demo":
		noArgs(cmd, args)
		runDemo()
	case "install":
		requirePackages("install", args)
	case "remove":
		requirePackages("remove", args)
	case "purge":
		requirePackages("purge", args)
	case "update":
		noArgs(cmd, args)
		runAPT("update", nil, nil)
	case "upgrade":
		noArgs(cmd, args)
		runAPT("upgrade", nil, nil)
	case "safe-upgrade":
		noArgs(cmd, args)
		runAPT("safe-upgrade", nil, nil)
	case "full-upgrade", "dist-upgrade":
		noArgs(cmd, args)
		runAPT("full-upgrade", nil, nil)
	case "autoremove":
		noArgs(cmd, args)
		runAPT("autoremove", nil, nil)
	case "clean":
		noArgs(cmd, args)
		runAPT("clean", nil, nil)
	case "download":
		requireDownload(args)
	case "policy", "depends", "rdepends":
		requireQuery(cmd, args)
	case "hold", "unhold":
		requirePackageMarks(cmd, args)
	case "check":
		noArgs(cmd, args)
		runReadOnlyTool("apt-get", []string{"check"}, "Checking package dependencies")
	case "verify":
		noArgs(cmd, args)
		verifyPackages()
	case "security":
		noArgs(cmd, args)
		securityAudit()
	case "history":
		showHistory(args)
	case "search":
		requireQuery("search", args)
	case "info":
		requireQuery("info", args)
	case "list":
		listInstalled(args)
	case "doctor":
		noArgs(cmd, args)
		doctor()
	case "repos", "repositories":
		showRepositories(args)
	case "speed":
		runSpeed(args)
	case "art", "ascii":
		showArt(args)
	case "theme", "themes":
		themeCommand(args)
	default:
		printUnknownCommand(cmd)
		os.Exit(2)
	}
}

func noArgs(command string, args []string) {
	if len(args) != 0 {
		fatal("usage: aqua " + command)
	}
}

func printHelp() {
	rows := [][]uiSegment{
		{{text: "  📦  PACKAGE CARE", color: purple + bold}},
		helpRow("⇣", "install <pkg...>", "Install one or more packages"),
		helpRow("⌫", "remove <pkg...>", "Remove packages, keep their settings"),
		helpRow("✕", "purge <pkg...>", "Remove packages and their system settings"),
		helpRow("⌕", "search <query>", "Find packages by name or description"),
		helpRow("ℹ", "info <package>", "See package details"),
		helpRow("▤", "list [filter]", "Installed, upgradable, manual or held packages"),
		helpRow("⇩", "download <pkg...>", "Download packages without installing them"),
		helpRow("⌖", "policy <pkg>", "Inspect package versions and origins"),
		helpRow("⌘", "depends <pkg>", "Inspect package dependencies"),
		helpRow("↳", "rdepends <pkg>", "Inspect reverse dependencies"),
		helpRow("⏸", "hold <pkg...>", "Prevent selected packages from upgrading"),
		helpRow("▶", "unhold <pkg...>", "Allow selected packages to upgrade"),
		{{text: "  ✦  SYSTEM & SOURCES", color: purple + bold}},
		helpRow("↻", "update", "Refresh software source indexes"),
		helpRow("⬆", "upgrade", "Apply all upgrades; preview package removals"),
		helpRow("⇧", "safe-upgrade", "Upgrade without removing packages"),
		helpRow("⇧", "full-upgrade", "Alias for upgrade"),
		helpRow("⌁", "autoremove", "Clean up unused dependencies"),
		helpRow("✓", "check", "Check dependency consistency"),
		helpRow("▣", "verify", "Audit installed package files"),
		helpRow("◷", "history [count]", "Review recent package transactions"),
		helpRow("◈", "repos [--all]", "Browse configured software sources"),
		helpRow("♧", "security", "Audit package trust settings"),
		helpRow("⚡", "speed [test|apply|reset]", "Check and tune index downloads"),
		helpRow("♧", "clean", "Clear downloaded package archives"),
		{{text: "  ✿  MAKE IT YOURS", color: purple + bold}},
		helpRow("◉", "theme list", "Browse Aqua color themes"),
		helpRow("✦", "theme set <name>", "Choose and save a theme"),
		helpRow("ฅ", "art [all]", "Meet the cat collection"),
		{{text: "  ♡  AQUA", color: purple + bold}},
		helpRow("?", "help", "Show this command guide"),
		helpRow("⌁", "doctor", "Check system requirements"),
		helpRow("◌", "demo", "Preview the animated Munch Bar"),
		helpRow("i", "version", "Show the installed Aqua version"),
		{{text: "  Tip: aqua search <term>  ·  aqua theme list", color: yellow}},
		{{text: "  /•᷅‎‎•᷄\\੭   Have fun. Be gentle with your packages.", color: cyan + bold}},
	}
	printStaticPanel("COMMAND GUIDE  ·  AQUA "+version, cyan, rows)
	fmt.Printf("%sMade with love by IrahaX for Percentlinux and other Debian based Linux / gnu's.%s\n", cyan+bold, reset)
}

func helpRow(icon, command, description string) []uiSegment {
	prefix := "  " + icon + "  " + command + "  "
	available := panelWidth - 2 - displayWidth(prefix)
	if available < 4 {
		available = 4
	}
	return []uiSegment{
		{text: prefix, color: cyan + bold},
		{text: oneLine(description, available), color: ice},
	}
}

func printUnknownCommand(command string) {
	command = oneLine(sanitizeTerminal(command), maxInt(8, panelWidth-22))
	rows := [][]uiSegment{
		{{text: "  /•᷅‎‎•᷄\\੭  Sorry, I do not recognize that command yet.", color: red + bold}},
		{{text: "  Unknown command: " + command, color: white}},
		{{text: "  Try  aqua help  to see what I can do.", color: ice}},
	}
	printStaticPanel("AQUA GOT CONFUSED", red, rows)
}

func requirePackages(action string, args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "%sUsage:%s aqua %s <package...>\n", yellow, reset, action)
		os.Exit(2)
	}
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") || hasUnsafeControl(arg) {
			fmt.Fprintf(os.Stderr, "%sAqua:%s invalid package argument %q\n", red, reset, arg)
			os.Exit(2)
		}
	}
	runAPT(action, args, args)
}

func requireQuery(action string, args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "%sUsage:%s aqua %s <query>\n", yellow, reset, action)
		os.Exit(2)
	}
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") || hasUnsafeControl(arg) {
			fatal("invalid query argument")
		}
	}
	switch action {
	case "search":
		searchPackages(args)
	case "info":
		showInfo(args)
	case "policy":
		runReadOnlyTool("apt-cache", append([]string{"policy"}, args...), "Inspecting package policy")
	case "depends":
		runReadOnlyTool("apt-cache", append([]string{"depends"}, args...), "Inspecting dependencies")
	case "rdepends":
		runReadOnlyTool("apt-cache", append([]string{"rdepends"}, args...), "Inspecting reverse dependencies")
	default:
		fatal("unknown query command")
	}
}

func runAPT(action string, packages []string, requested []string) {
	if _, err := exec.LookPath("apt-get"); err != nil {
		fatal("the system package engine was not found. Aqua requires Debian package tools.")
	}

	if needsConfirmation(action) {
		confirmed, noChanges := confirmPlan(action, packages)
		if noChanges {
			return
		}
		if !confirmed {
			fmt.Printf("%sAqua: cancelled. No package changes were made.%s\n", yellow, reset)
			return
		}
	}

	state := progressState{phase: phaseLabel(action), message: "Preparing your request...", requested: requested}
	cmd, err := aptCommand(action, packages)
	if err != nil {
		fatal(err.Error())
	}
	cmd.Stdin = os.Stdin
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fatal("could not open the operation status stream: " + err.Error())
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		fatal("could not open the operation diagnostic stream: " + err.Error())
	}

	if err := cmd.Start(); err != nil {
		fatal("could not start the system package operation: " + err.Error())
	}

	// Show the initial frame immediately so installs never look idle while
	// the system resolves packages or establishes its first connection.
	interactive := isTerminal(os.Stdout)
	renderer := newRenderer(interactive)
	renderer.draw(state)
	renderer.animate()

	var logs []string
	var stderrDone = make(chan struct{})
	go func() {
		defer close(stderrDone)
		scanner := bufio.NewScanner(stderr)
		scanner.Buffer(make([]byte, 4096), 1024*1024)
		for scanner.Scan() {
			line := sanitizeTerminal(scanner.Text())
			// Keep privilege prompts and system diagnostics visible as they happen.
			fmt.Fprintln(os.Stderr, line)
		}
	}()

	statusScanner := bufio.NewScanner(stdout)
	statusScanner.Buffer(make([]byte, 4096), 1024*1024)
	for statusScanner.Scan() {
		line := sanitizeTerminal(statusScanner.Text())
		if parseStatusLine(line, &state) {
			state.ticks++
			renderer.draw(state)
		} else if strings.TrimSpace(line) != "" {
			logs = appendBounded(logs, line, 18)
		}
	}
	readErr := statusScanner.Err()
	waitErr := cmd.Wait()
	<-stderrDone
	renderer.finish(state, waitErr == nil)

	if len(logs) > 0 && (waitErr != nil || !interactive || !renderer.started) {
		fmt.Printf("\n%sOperation details%s\n", bold+blue, reset)
		for _, line := range logs {
			fmt.Println(line)
		}
	}
	if readErr != nil {
		fmt.Fprintf(os.Stderr, "%sAqua:%s could not read operation status: %v\n", red, reset, readErr)
	}
	if waitErr != nil {
		if errors.Is(waitErr, exec.ErrNotFound) {
			fmt.Fprintln(os.Stderr, "Check that the system package tools and sudo are installed.")
		}
		os.Exit(1)
	}
}

func needsConfirmation(action string) bool {
	switch action {
	case "install", "remove", "purge", "upgrade", "safe-upgrade", "full-upgrade", "autoremove":
		return true
	default:
		return false
	}
}

func confirmPlan(action string, packages []string) (bool, bool) {
	if !isTerminal(os.Stdin) {
		fmt.Fprintf(os.Stderr, "%sAqua:%s refusing to change packages without an interactive confirmation.\n", yellow, reset)
		return false, false
	}
	args := []string{"-s", aptVerb(action)}
	if len(packages) > 0 {
		args = append(args, "--")
		args = append(args, packages...)
	}
	sim := exec.Command("apt-get", args...)
	sim.Env = withEnv(os.Environ(), "LC_ALL", "C")
	output, err := sim.CombinedOutput()
	if err != nil {
		fmt.Fprintf(os.Stderr, "%sAqua:%s could not prepare the change preview: %v\n", red, reset, err)
		return false, false
	}
	if noPackageChanges(string(output)) {
		printNotice("✓", "NOTHING TO CHANGE", "Everything is already in the requested state.", green)
		return false, true
	}
	printChangePreview(string(output))
	fmt.Printf("\n%sProceed with these changes? [y/N]:%s ", bold+cyan, reset)
	reader := bufio.NewReader(os.Stdin)
	answer, readErr := reader.ReadString('\n')
	if readErr != nil && len(answer) == 0 {
		return false, false
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes", false
}

func printStaticPanel(title, titleColor string, rows [][]uiSegment) {
	updatePanelWidth()
	fmt.Println(rainbowBorder('╭', '╮', panelWidth, 1, false))
	titleRow := []uiSegment{{text: " ◈  AQUA", color: cyan + bold}, {text: "   " + title, color: titleColor + bold}}
	fmt.Println(renderPanelRow(titleRow, 1, 0))
	for i, row := range rows {
		fmt.Println(renderPanelRow(row, 1, i+1))
	}
	fmt.Println(rainbowBorder('╰', '╯', panelWidth, 3, true))
}

func printNotice(icon, title, detail, color string) {
	printStaticPanel(title, color, [][]uiSegment{{
		{text: " " + icon + "  ", color: color + bold},
		{text: detail, color: ice},
	}})
}

func printChangePreview(output string) {
	rows := [][]uiSegment{}
	scanner := bufio.NewScanner(strings.NewReader(output))
	for scanner.Scan() {
		raw := sanitizeTerminal(scanner.Text())
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "Reading package lists") || strings.HasPrefix(line, "Building dependency tree") || strings.HasPrefix(line, "Reading state information") {
			continue
		}
		isIndentedPackage := strings.HasPrefix(raw, "  ")
		if isIndentedPackage || strings.HasPrefix(line, "The following") || strings.HasPrefix(line, "Suggested packages:") || strings.HasPrefix(line, "Recommended packages:") || strings.Contains(line, "upgraded,") || strings.HasPrefix(line, "Need to get") || strings.HasPrefix(line, "After this operation") || strings.HasPrefix(line, "WARNING:") || strings.HasPrefix(line, "Inst ") || strings.HasPrefix(line, "Remv ") || strings.HasPrefix(line, "Conf ") {
			rows = append(rows, []uiSegment{{text: "  •  " + oneLine(line, 56), color: ice}})
		}
	}
	if len(rows) == 0 {
		rows = append(rows, []uiSegment{{text: "  •  Review the requested package changes below.", color: ice}})
	}
	if len(rows) > 8 {
		rows = append(rows[:8], []uiSegment{{text: "  …  More details omitted for a cleaner preview.", color: dim}})
	}
	printStaticPanel("CHANGE PREVIEW", cyan, rows)
}

func noPackageChanges(output string) bool {
	re := regexp.MustCompile(`(?i)(\d+)\s+upgraded,\s*(\d+)\s+newly installed,\s*(\d+)\s+to remove`)
	m := re.FindStringSubmatch(output)
	if len(m) != 4 {
		return false
	}
	return m[1] == "0" && m[2] == "0" && m[3] == "0"
}

func aptCommand(action string, packages []string) (*exec.Cmd, error) {
	// The shell only forwards fixed argv values; package names are never interpolated
	// into shell source. FD 3 carries APT's documented machine-readable progress.
	shellScript := `export LC_ALL=C; exec apt-get -y -o APT::Status-Fd=3 "$@" 3>&1`
	argv := []string{"-c", shellScript, "aqua", aptVerb(action)}
	if len(packages) > 0 {
		argv = append(argv, "--")
		argv = append(argv, packages...)
	}
	if os.Geteuid() == 0 {
		return exec.Command("sh", argv...), nil
	}
	if _, err := exec.LookPath("sudo"); err != nil {
		return nil, fmt.Errorf("sudo is required to run APT operations as a normal user; install sudo or run Aqua as root")
	}
	sudoArgs := append([]string{"sh"}, argv...)
	return exec.Command("sudo", sudoArgs...), nil
}

func aptVerb(action string) string {
	switch action {
	case "upgrade", "full-upgrade":
		return "dist-upgrade"
	case "safe-upgrade":
		return "upgrade"
	default:
		return action
	}
}

func phaseLabel(action string) string {
	switch action {
	case "install":
		return "PREPARING TO INSTALL"
	case "remove":
		return "PREPARING TO REMOVE"
	case "purge":
		return "PREPARING TO PURGE"
	case "update":
		return "REFRESHING REPOSITORIES"
	case "upgrade", "full-upgrade":
		return "UPGRADING SYSTEM"
	case "safe-upgrade":
		return "UPGRADING WITHOUT REMOVALS"
	case "autoremove":
		return "CLEANING UNUSED PACKAGES"
	case "clean":
		return "CLEANING PACKAGE CACHE"
	default:
		return strings.ToUpper(action)
	}
}

func parseStatusLine(line string, state *progressState) bool {
	parts := strings.SplitN(line, ":", 4)
	if len(parts) < 4 {
		if parts[0] == "pmerror" || parts[0] == "error" {
			state.phase = "SYSTEM REPORTED AN ERROR"
			state.message = strings.TrimSpace(sanitizeTerminal(strings.Join(parts[1:], ": ")))
			return true
		}
		return false
	}
	switch parts[0] {
	case "dlstatus":
		state.phase = "DOWNLOADING"
		if n, err := strconv.Atoi(strings.TrimSpace(parts[1])); err == nil {
			state.itemCurrent = n
		}
		if p, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64); err == nil {
			state.percent = clamp(p, 0, 100)
		}
		state.message = strings.TrimSpace(sanitizeTerminal(parts[3]))
		if match := fileCountRE.FindStringSubmatch(state.message); len(match) == 3 {
			state.itemCurrent, _ = strconv.Atoi(match[1])
			state.itemTotal, _ = strconv.Atoi(match[2])
		}
		return true
	case "pmstatus":
		state.phase = "INSTALLING / CONFIGURING"
		state.packageName = strings.TrimSpace(sanitizeTerminal(parts[1]))
		if p, err := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64); err == nil {
			state.percent = clamp(p, 0, 100)
		}
		state.message = strings.TrimSpace(sanitizeTerminal(parts[3]))
		return true
	case "pmerror", "error":
		state.phase = "SYSTEM REPORTED AN ERROR"
		state.message = strings.TrimSpace(sanitizeTerminal(strings.Join(parts[1:], ": ")))
		return true
	case "media-change":
		state.phase = "WAITING FOR MEDIA"
		state.message = strings.TrimSpace(sanitizeTerminal(parts[3]))
		return true
	default:
		return false
	}
}

func searchPackages(query []string) {
	cmd := exec.Command("apt-cache", append([]string{"search"}, query...)...)
	cmd.Env = withEnv(os.Environ(), "LC_ALL", "C")
	out, err := cmd.Output()
	if err != nil {
		fatal("package search failed: " + err.Error())
	}
	if len(out) == 0 {
		fmt.Printf("%sNo packages matched that search.%s\n", yellow, reset)
		return
	}
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := sanitizeTerminal(scanner.Text())
		name, desc, ok := strings.Cut(line, " - ")
		if !ok {
			fmt.Println(line)
			continue
		}
		fmt.Printf("%s%-28s%s %s\n", cyan, name, reset, desc)
	}
}

func showInfo(packages []string) {
	cmd := exec.Command("apt-cache", append([]string{"show"}, packages...)...)
	cmd.Env = withEnv(os.Environ(), "LC_ALL", "C")
	out, err := cmd.Output()
	if err != nil {
		fatal("package details could not be read: " + err.Error())
	}
	fmt.Print(sanitizeTerminal(string(out)))
}

func listInstalled(args []string) {
	var aptArgs []string
	switch {
	case len(args) == 0 || (len(args) == 1 && args[0] == "--installed"):
		aptArgs = []string{"list", "--installed"}
	case len(args) == 1 && args[0] == "--upgradable":
		aptArgs = []string{"list", "--upgradable"}
	case len(args) == 1 && args[0] == "--held":
		runReadOnlyTool("apt-mark", []string{"showhold"}, "Held packages")
		return
	case len(args) == 1 && args[0] == "--manual":
		runReadOnlyTool("apt-mark", []string{"showmanual"}, "Manually installed packages")
		return
	default:
		fatal("usage: aqua list [--installed|--upgradable|--held|--manual]")
	}
	runReadOnlyTool("apt", aptArgs, "Listing packages")
}

func doctor() {
	name, id, versionID := readOSRelease()
	archBytes, _ := exec.Command("dpkg", "--print-architecture").Output()
	arch := string(archBytes)
	fmt.Printf("%sAQUA DOCTOR%s\n", bold+cyan, reset)
	checks := []struct {
		name, binary string
		required     bool
	}{
		{"Package engine", "apt-get", true}, {"Package database", "dpkg", true},
		{"Package search", "apt-cache", true}, {"Package marks", "apt-mark", true},
		{"Privilege helper", "sudo", os.Geteuid() != 0},
	}
	allOK := true
	for _, check := range checks {
		path, err := exec.LookPath(check.binary)
		if err != nil {
			mark := "!"
			if check.required {
				mark = "✗"
				allOK = false
			}
			fmt.Printf("  %s%s%s %-16s %s\n", yellow, mark, reset, check.name, "not found")
		} else {
			fmt.Printf("  %s✓%s %-16s %s\n", green, reset, check.name, dim+path+reset)
		}
	}
	fmt.Printf("\n  OS: %s (%s %s)\n", sanitizeTerminal(name), sanitizeTerminal(id), sanitizeTerminal(versionID))
	fmt.Printf("  Runtime: %s/%s · dpkg architecture: %s\n", runtime.GOOS, runtime.GOARCH, sanitizeTerminal(strings.TrimSpace(arch)))
	fmt.Printf("  Aqua: %s\n", version)
	if repos, err := readRepositories(true); err == nil {
		active := 0
		for _, repo := range repos {
			if repo.Enabled {
				active++
			}
		}
		fmt.Printf("  Software sources: %d active / %d total\n", active, len(repos))
	}
	if !allOK {
		fmt.Printf("\n  %sSome required package tools are missing.%s\n", yellow, reset)
	}
}

func requireDownload(args []string) {
	if len(args) == 0 {
		fatal("usage: aqua download <package...>")
	}
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") || hasUnsafeControl(arg) {
			fatal("invalid package argument")
		}
	}
	argv := append([]string{"download"}, args...)
	cmd := exec.Command("apt-get", argv...)
	cmd.Env = withEnv(os.Environ(), "LC_ALL", "C")
	out, err := cmd.CombinedOutput()
	if len(out) > 0 {
		fmt.Print(sanitizeTerminal(string(out)))
	}
	if err != nil {
		fatal("download failed: " + err.Error())
	}
}

func requirePackageMarks(action string, args []string) {
	if len(args) == 0 {
		fatal("usage: aqua " + action + " <package...>")
	}
	for _, arg := range args {
		if strings.HasPrefix(arg, "-") || hasUnsafeControl(arg) {
			fatal("invalid package argument")
		}
	}
	if !confirmSimple("Mark " + strings.Join(args, ", ") + " as " + map[string]string{"hold": "held", "unhold": "unheld"}[action] + "? [y/N]: ") {
		fmt.Printf("%sAqua:%s cancelled. No package marks were changed.%s\n", yellow, reset, reset)
		return
	}
	argv := append([]string{action}, args...)
	cmd := privilegedCommand("apt-mark", argv...)
	cmd.Stdout, cmd.Stderr, cmd.Stdin = os.Stdout, os.Stderr, os.Stdin
	if err := cmd.Run(); err != nil {
		fatal("could not update package marks: " + err.Error())
	}
	printNotice("✓", "PACKAGE MARKS UPDATED", "Selected packages are now "+map[string]string{"hold": "held", "unhold": "unheld"}[action]+".", green)
}

func privilegedCommand(name string, args ...string) *exec.Cmd {
	if os.Geteuid() == 0 {
		return exec.Command(name, args...)
	}
	if _, err := exec.LookPath("sudo"); err != nil {
		fatal("sudo is required for this operation")
	}
	return exec.Command("sudo", append([]string{name}, args...)...)
}

func runReadOnlyTool(name string, args []string, label string) {
	cmd := exec.Command(name, args...)
	cmd.Env = withEnv(os.Environ(), "LC_ALL", "C")
	out, err := cmd.CombinedOutput()
	if len(out) > 0 {
		fmt.Print(sanitizeTerminal(string(out)))
	}
	if err != nil {
		fatal(label + " failed: " + err.Error())
	}
}

func verifyPackages() {
	fmt.Printf("%sPACKAGE INTEGRITY CHECK%s\n", bold+cyan, reset)
	audit, auditErr := exec.Command("dpkg", "--audit").CombinedOutput()
	verify, verifyErr := exec.Command("dpkg", "--verify").CombinedOutput()
	if len(audit) == 0 && auditErr == nil {
		fmt.Printf("  %s✓%s No partially installed packages reported.\n", green, reset)
	} else {
		fmt.Printf("  %s⚠%s Package database audit reported items:\n", yellow, reset)
		fmt.Print(sanitizeTerminal(string(audit)))
	}
	if len(verify) == 0 && verifyErr == nil {
		fmt.Printf("  %s✓%s No file-integrity differences reported by available package checks.\n", green, reset)
	} else {
		fmt.Printf("  %s⚠%s File verification reported differences (missing or modified files may be intentional):\n", yellow, reset)
		fmt.Print(sanitizeTerminal(string(verify)))
	}
	if auditErr != nil || verifyErr != nil {
		fatal("one or more integrity checks could not complete")
	}
	fmt.Println("Note: verification is limited to checksums recorded by installed packages.")
}

func withEnv(env []string, key, value string) []string {
	out := make([]string, 0, len(env)+1)
	prefix := key + "="
	for _, item := range env {
		if !strings.HasPrefix(item, prefix) {
			out = append(out, item)
		}
	}
	return append(out, prefix+value)
}

func hasUnsafeControl(s string) bool {
	for _, r := range s {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return true
		}
	}
	return false
}

func sanitizeTerminal(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r == '\n' || r == '\t' || (!unicode.IsControl(r) && !unicode.Is(unicode.Cf, r)) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

type renderer struct {
	interactive bool
	started     bool
	lines       int
	mu          sync.Mutex
	current     progressState
	frame       int
	stop        chan struct{}
	done        chan struct{}
	finished    bool
}

var panelWidth = 64 // inner width; the outer frame follows the terminal width

func newRenderer(interactive bool) *renderer {
	if interactive {
		updatePanelWidth()
	}
	return &renderer{interactive: interactive}
}

func (r *renderer) draw(s progressState) {
	if !r.interactive {
		fmt.Printf("Aqua • %s • %.1f%% • %s\n", s.phase, s.percent, oneLine(s.message, 72))
		return
	}
	r.mu.Lock()
	r.current = s
	r.frame++
	r.renderLocked()
	r.mu.Unlock()
}

// animate keeps the border moving even while the package engine is quiet
// (for example, while it is resolving dependencies or waiting on a mirror).
func (r *renderer) animate() {
	if !r.interactive {
		return
	}
	r.mu.Lock()
	if r.stop != nil {
		r.mu.Unlock()
		return
	}
	r.stop = make(chan struct{})
	r.done = make(chan struct{})
	stop, done := r.stop, r.done
	r.mu.Unlock()

	go func() {
		defer close(done)
		ticker := time.NewTicker(110 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
				r.mu.Lock()
				if !r.finished {
					r.frame++
					r.renderLocked()
				}
				r.mu.Unlock()
			}
		}
	}()
}

func (r *renderer) renderLocked() {
	if r.interactive {
		updatePanelWidth()
	}
	if r.started {
		fmt.Printf("\033[%dA", r.lines)
	} else {
		fmt.Print("\033[?25l")
	}
	lines := buildProgressLines(r.current, r.frame, r.finished)
	for _, line := range lines {
		fmt.Printf("\r\033[2K%s\n", line)
	}
	r.lines = len(lines)
	r.started = true
}

func (r *renderer) finish(s progressState, success bool) {
	if r.interactive {
		r.mu.Lock()
		stop, done := r.stop, r.done
		r.mu.Unlock()
		if stop != nil {
			close(stop)
			<-done
		}
		r.mu.Lock()
		if s.phase != "" {
			r.current = s
		}
		r.finished = true
		r.current.message = "Operation completed successfully"
		if !success {
			r.current.message = "Operation could not be completed"
		}
		r.frame++
		r.renderLocked()
		fmt.Print("\033[?25h\n")
		r.mu.Unlock()
		return
	}
	if success {
		fmt.Printf("%s✓%s Operation completed successfully. %sฅ^•u•^ฅ%s\n", green, reset, cyan, reset)
	} else {
		fmt.Printf("%s✕%s Operation could not be completed. %sฅ•́︿•̀ฅ%s\n", red, reset, cyan, reset)
	}
}

type uiSegment struct {
	text  string
	color string
}

func buildProgressLines(s progressState, frame int, finished bool) []string {
	phaseIcon := "◈"
	switch s.phase {
	case "DOWNLOADING":
		phaseIcon = "⇣"
	case "INSTALLING / CONFIGURING":
		phaseIcon = "▣"
	case "UPGRADING SYSTEM":
		phaseIcon = "↻"
	case "REFRESHING REPOSITORIES":
		phaseIcon = "⌕"
	case "CLEANING UNUSED PACKAGES", "CLEANING PACKAGE CACHE":
		phaseIcon = "✦"
	}
	phase := s.phase
	if phase == "" {
		phase = "WORKING"
	}

	requested := "System operation"
	if len(s.requested) > 0 {
		requested = oneLine(strings.Join(s.requested, ", "), maxInt(12, panelWidth-22))
	}
	stage := "Getting things ready"
	if s.itemTotal > 0 {
		stage = fmt.Sprintf("Item %d of %d", s.itemCurrent, s.itemTotal)
	} else if s.itemCurrent > 0 {
		stage = fmt.Sprintf("Item %d", s.itemCurrent)
	}
	if s.packageName != "" {
		stage = s.packageName
	}
	detail := oneLine(s.message, maxInt(12, panelWidth-18))
	if detail == "" {
		detail = "Getting everything ready..."
	}

	cat := "ᓚᘏᗢ"
	percent := clamp(s.percent, 0, 100)
	progressPrefix := " ⇢  "
	barWidth := panelWidth - 2 - displayWidth(progressPrefix) - 1
	if barWidth < displayWidth(cat)+4 {
		barWidth = displayWidth(cat) + 4
	}
	catWidth := displayWidth(cat)
	travel := barWidth - catWidth
	pos := int(math.Round((percent / 100) * float64(travel)))
	if pos < 0 {
		pos = 0
	}
	if pos > travel {
		pos = travel
	}
	prefix := strings.Repeat("━", pos)
	suffix := strings.Repeat("─", travel-pos)
	progressParts := []uiSegment{
		{text: progressPrefix, color: blue + bold},
		{text: prefix, color: cyan + bold},
		{text: cat, color: purple + bold},
		{text: suffix, color: blue},
	}

	statusIcon, statusText, statusColor := "✧", "nyam nyam... munching along", purple
	if finished {
		if strings.Contains(strings.ToLower(s.message), "could not") {
			statusIcon, statusText, statusColor = "✕", "Something went wrong", red
		} else {
			statusIcon, statusText, statusColor = "✓", "All done • nice and tidy", green
		}
	}
	catFace := `/•᷅‎‎•᷄\੭`
	lines := [][]uiSegment{
		{{text: "  " + phaseIcon + "  AQUA", color: cyan + bold}, {text: "   " + phase, color: ice + bold}},
		{{text: "  📦  PACKAGE  ", color: purple + bold}, {text: requested, color: white}},
		{{text: "  ▸  TASK     ", color: blue + bold}, {text: stage, color: ice}},
		{{text: "  ◉  DETAILS  ", color: cyan + bold}, {text: detail, color: white}},
		progressParts,
		{{text: fmt.Sprintf("  %5.1f%%", percent), color: ice + bold}, {text: "     " + catFace, color: cyan + bold}, {text: "  NYAM NYAM", color: purple + bold}},
		{{text: "  " + statusIcon + "  " + statusText, color: statusColor + bold}},
	}

	out := make([]string, 0, len(lines)+2)
	out = append(out, rainbowBorder('╭', '╮', panelWidth, frame, false))
	for i, row := range lines {
		out = append(out, renderPanelRow(row, frame, i))
	}
	out = append(out, rainbowBorder('╰', '╯', panelWidth, frame+2, true))
	return out
}

func renderPanelRow(parts []uiSegment, frame, row int) string {
	plainWidth := 0
	for _, part := range parts {
		plainWidth += displayWidth(part.text)
	}
	if plainWidth > panelWidth-2 {
		parts = truncateSegments(parts, panelWidth-2)
		plainWidth = 0
		for _, part := range parts {
			plainWidth += displayWidth(part.text)
		}
	}
	leftColor := borderPalette[(frame/2+row)%len(borderPalette)]
	var b strings.Builder
	b.WriteString(leftColor)
	b.WriteRune('│')
	b.WriteString(reset)
	b.WriteRune(' ')
	for _, part := range parts {
		if part.color != "" {
			b.WriteString(part.color)
		}
		b.WriteString(part.text)
		if part.color != "" {
			b.WriteString(reset)
		}
	}
	b.WriteString(strings.Repeat(" ", panelWidth-2-plainWidth))
	b.WriteRune(' ')
	rightColor := borderPalette[(frame/2+row+3)%len(borderPalette)]
	b.WriteString(rightColor)
	b.WriteRune('│')
	b.WriteString(reset)
	return b.String()
}

func truncateSegments(parts []uiSegment, maxWidth int) []uiSegment {
	var out []uiSegment
	used := 0
	for _, part := range parts {
		var b strings.Builder
		for _, r := range part.text {
			w := runeCellWidth(r)
			if used+w > maxWidth {
				break
			}
			b.WriteRune(r)
			used += w
		}
		if b.Len() > 0 {
			out = append(out, uiSegment{text: b.String(), color: part.color})
		}
		if used >= maxWidth {
			break
		}
	}
	return out
}

func rainbowBorder(left, right rune, width, frame int, reverse bool) string {
	var b strings.Builder
	start := frame
	if reverse {
		start = frame + len(borderPalette)/2
	}
	b.WriteString(borderPalette[start%len(borderPalette)])
	b.WriteRune(left)
	b.WriteString(reset)
	for i := 0; i < width; i++ {
		idx := (start + i) % len(borderPalette)
		if reverse {
			idx = (start + len(borderPalette) - (i % len(borderPalette))) % len(borderPalette)
		}
		b.WriteString(borderPalette[idx])
		b.WriteRune('─')
		b.WriteString(reset)
	}
	b.WriteString(borderPalette[(start+width)%len(borderPalette)])
	b.WriteRune(right)
	b.WriteString(reset)
	return b.String()
}

func runDemo() {
	fmt.Printf("%sAqua preview — simulated progress only; no packages will be changed.%s\n", yellow, reset)
	r := newRenderer(isTerminal(os.Stdout))
	start := time.Now()
	for i := 0; i <= 100; i += 2 {
		s := progressState{phase: "DOWNLOADING", percent: float64(i), message: fmt.Sprintf("Downloading demo-package.deb (%s remaining)", time.Duration(100-i)*90*time.Millisecond), packageName: "", itemCurrent: 1, itemTotal: 1, requested: []string{"demo-package"}, ticks: i / 2}
		if i >= 72 {
			s.phase = "INSTALLING / CONFIGURING"
			s.packageName = "demo-package"
			s.message = "Unpacking and configuring demo-package"
		}
		r.draw(s)
		time.Sleep(70 * time.Millisecond)
	}
	r.finish(progressState{}, true)
	fmt.Printf("%sDemo duration: %s%s\n", dim, time.Since(start).Round(time.Millisecond), reset)
}

func appendBounded(items []string, item string, limit int) []string {
	items = append(items, item)
	if len(items) > limit {
		items = items[len(items)-limit:]
	}
	return items
}

func oneLine(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	runes := []rune(s)
	if len(runes) > max {
		return string(runes[:max-1]) + "…"
	}
	return s
}

func clamp(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func fatal(message string) {
	fmt.Fprintf(os.Stderr, "%sAqua:%s %s\n", red, reset, sanitizeTerminal(message))
	os.Exit(1)
}
