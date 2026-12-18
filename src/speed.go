package main

import (
	"bufio"
	"fmt"
	"net"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
)

const aquaSpeedConfig = "/etc/apt/apt.conf.d/90aqua-performance"

func runSpeed(args []string) {
	if len(args) == 0 || args[0] == "status" {
		showSpeedStatus()
		return
	}
	switch args[0] {
	case "test":
		if len(args) != 1 {
			fatal("usage: aqua speed test")
		}
		testRepositoryLatency()
	case "apply":
		if len(args) != 1 {
			fatal("usage: aqua speed apply")
		}
		if !confirmSimple("Apply Aqua's lightweight download profile? This skips translated package-description indexes and keeps normal security checks. [y/N]: ") {
			fmt.Printf("%sAqua:%s speed profile unchanged.\n", yellow, reset)
			return
		}
		if existing, err := os.ReadFile(aquaSpeedConfig); err == nil && !strings.Contains(string(existing), "Managed by Aqua") {
			fatal(aquaSpeedConfig + " already exists and is not marked as Aqua-managed; refusing to overwrite it")
		}
		content := "// Managed by Aqua. Remove this file with: aqua speed reset\n" +
			"Acquire::Languages \"none\";\n" +
			"Acquire::Retries \"3\";\n"
		if err := writeSystemFile(aquaSpeedConfig, content); err != nil {
			fatal("could not apply download profile: " + err.Error())
		}
		fmt.Printf("%s✓ Aqua lightweight profile applied.%s\n", green, reset)
		fmt.Println("This reduces translation-index downloads during 'aqua update'. It does not increase your internet link speed or change .deb package payloads.")
		showSpeedStatus()
	case "reset":
		if len(args) != 1 {
			fatal("usage: aqua speed reset")
		}
		if !confirmSimple("Remove Aqua's download profile? [y/N]: ") {
			fmt.Printf("%sAqua:%s speed profile unchanged.\n", yellow, reset)
			return
		}
		if existing, err := os.ReadFile(aquaSpeedConfig); err == nil && !strings.Contains(string(existing), "Managed by Aqua") {
			fatal(aquaSpeedConfig + " is not marked as Aqua-managed; refusing to remove it")
		}
		if err := removeSystemFile(aquaSpeedConfig); err != nil {
			fatal("could not remove download profile: " + err.Error())
		}
		fmt.Printf("%s✓ Aqua profile removed. System defaults and other config files are untouched.%s\n", green, reset)
	default:
		fatal("usage: aqua speed [status|test|apply|reset]")
	}
}

func showSpeedStatus() {
	values := aptConfigValues([]string{"Acquire::Queue-Mode", "Acquire::http::Pipeline-Depth", "Acquire::Languages", "Acquire::Retries"})
	queue := values["Acquire::Queue-Mode"]
	if queue == "" {
		queue = "host (default)"
	}
	pipeline := values["Acquire::http::Pipeline-Depth"]
	if pipeline == "" {
		pipeline = "10 (system default)"
	}
	langs := values["Acquire::Languages"]
	if langs == "" {
		langs = "environment + English (default)"
	}
	retries := values["Acquire::Retries"]
	if retries == "" {
		retries = "0 (default)"
	}
	fmt.Printf("%s╭─ ⚡ AQUA • DOWNLOAD PROFILE ───────────────────────────────╮%s\n", cyan+bold, reset)
	printPanelLine("Connection queue", sanitizeTerminal(queue))
	printPanelLine("HTTP pipeline", sanitizeTerminal(pipeline))
	printPanelLine("Translations", sanitizeTerminal(langs))
	printPanelLine("Retries", sanitizeTerminal(retries))
	fmt.Printf("%s╰────────────────────────────────────────────────────────╯%s\n", cyan, reset)
	fmt.Println("APT already pipelines HTTP requests and can fetch from different hosts in parallel.")
	fmt.Println("A responsive mirror is usually the biggest speed improvement; Aqua never fakes throughput or weakens signature checks.")
	fmt.Printf("Try: %saqua speed test%s to compare repository connection latency, %saqua repos%s to review sources, or %saqua speed apply%s for smaller update-index downloads.\n", cyan, reset, cyan, reset, cyan, reset)
}

func aptConfigValues(keys []string) map[string]string {
	wanted := make(map[string]bool, len(keys))
	for _, key := range keys {
		wanted[strings.ToLower(key)] = true
	}
	out := make(map[string]string, len(keys))
	cmd := exec.Command("apt-config", "dump")
	cmd.Env = withEnv(os.Environ(), "LC_ALL", "C")
	data, err := cmd.Output()
	if err != nil {
		return out
	}
	scanner := bufio.NewScanner(strings.NewReader(string(data)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		key, value, ok := strings.Cut(line, " ")
		if !ok || !wanted[strings.ToLower(key)] {
			continue
		}
		out[key] = strings.Trim(strings.TrimSpace(value), "\";")
	}
	return out
}

func printPanelLine(label, value string) {
	fmt.Printf("%s│%s  %s%-18s%s %s%s%s\n", blue, reset, ice, label, reset, white, value, reset)
}

func confirmSimple(prompt string) bool {
	if !isTerminal(os.Stdin) {
		fmt.Fprintf(os.Stderr, "%sAqua:%s refusing to change system package configuration without interactive confirmation.\n", yellow, reset)
		return false
	}
	fmt.Printf("%s%s%s", bold+cyan, prompt, reset)
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil && answer == "" {
		return false
	}
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

func writeSystemFile(path, content string) error {
	if os.Geteuid() == 0 {
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			return err
		}
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to replace a symbolic link at %s", path)
		} else if err != nil && !os.IsNotExist(err) {
			return err
		}
		tmp, err := os.CreateTemp(filepath.Dir(path), ".aqua-apt-config-*.tmp")
		if err != nil {
			return err
		}
		tmpName := tmp.Name()
		defer os.Remove(tmpName)
		if _, err := tmp.WriteString(content); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Chmod(0644); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Sync(); err != nil {
			tmp.Close()
			return err
		}
		if err := tmp.Close(); err != nil {
			return err
		}
		return os.Rename(tmpName, path)
	}
	tmp, err := os.CreateTemp("", "aqua-apt-config-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer os.Remove(name)
	if _, err := tmp.WriteString(content); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	cmd := exec.Command("sudo", "install", "-D", "-m", "0644", name, path)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("sudo install failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func removeSystemFile(path string) error {
	if os.Geteuid() == 0 {
		if info, err := os.Lstat(path); err == nil && info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("refusing to remove a symbolic link at %s", path)
		} else if err != nil && !os.IsNotExist(err) {
			return err
		}
		if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	cmd := exec.Command("sudo", "rm", "-f", path)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("sudo rm failed: %w: %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func showArt(args []string) {
	if len(args) > 1 || (len(args) == 1 && args[0] != "all") {
		fatal("usage: aqua art [all]")
	}
	arts := [][]string{
		{"      /\\_/\\", "     ( o.o )", "      > ^ <"},
		{"      /\\_/\\", "     ( -.- ) zZ", "      > ^ <"},
		{"      /) /)", "     ( . . )", "     ( づ♡"},
		{"      |\\---/|", "      | o_o |", "       \\_^_/"},
		{"      /\\_____/\\", "     /  o   o  \\", "    ( ==  ^  == )", "     )         (", "    (           )", "   ( (  )   (  ) )"},
	}
	if len(args) == 0 {
		arts = arts[:4]
	}
	for i, art := range arts {
		color := []string{cyan, ice, purple, blue, cyan}[i%5]
		for _, line := range art {
			fmt.Printf("%s%s%s\n", color, line, reset)
		}
		if i < len(arts)-1 {
			fmt.Println()
		}
	}
	fmt.Printf("%sAqua says: nyam nyam!%s\n", green, reset)
}

type repositoryProbe struct {
	host    string
	address string
	latency time.Duration
	err     error
}

// testRepositoryLatency performs a read-only TCP connect check against active
// repository hosts. It reports connection latency, not download throughput.
func testRepositoryLatency() {
	repos, err := readRepositories(false)
	if err != nil {
		fatal("could not read software sources: " + err.Error())
	}
	seen := map[string]bool{}
	var targets []repositoryProbe
	for _, repo := range repos {
		u, err := url.Parse(repo.URI)
		if err != nil || u.Hostname() == "" {
			continue
		}
		host := u.Hostname()
		port := u.Port()
		if port == "" {
			switch strings.ToLower(u.Scheme) {
			case "https":
				port = "443"
			case "http":
				port = "80"
			default:
				continue
			}
		}
		address := net.JoinHostPort(host, port)
		if !seen[address] {
			seen[address] = true
			targets = append(targets, repositoryProbe{host: host, address: address})
		}
	}
	if len(targets) == 0 {
		fmt.Printf("%sAqua:%s no active HTTP(S) repository hosts to test.\n", yellow, reset)
		return
	}

	fmt.Printf("%s╭─ ⚡ AQUA • REPOSITORY LATENCY ────────────────────────────╮%s\n", cyan+bold, reset)
	workers := minInt(8, len(targets))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				start := time.Now()
				conn, err := (&net.Dialer{Timeout: 2500 * time.Millisecond}).Dial("tcp", targets[i].address)
				targets[i].latency = time.Since(start)
				targets[i].err = err
				if conn != nil {
					_ = conn.Close()
				}
			}
		}()
	}
	for i := range targets {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	sort.SliceStable(targets, func(i, j int) bool {
		if (targets[i].err == nil) != (targets[j].err == nil) {
			return targets[i].err == nil
		}
		return targets[i].latency < targets[j].latency
	})
	for _, target := range targets {
		if target.err != nil {
			fmt.Printf("%s│%s  %s●%s %-32s %s\n", blue, reset, red, reset, oneLine(sanitizeTerminal(target.host), 32), dim+"unreachable / timed out"+reset)
			continue
		}
		latencyColor := green
		if target.latency > 250*time.Millisecond {
			latencyColor = yellow
		}
		if target.latency > 700*time.Millisecond {
			latencyColor = red
		}
		fmt.Printf("%s│%s  %s●%s %-32s %s%4.0f ms%s\n", blue, reset, latencyColor, reset, oneLine(sanitizeTerminal(target.host), 32), latencyColor, float64(target.latency.Microseconds())/1000, reset)
	}
	fmt.Printf("%s╰────────────────────────────────────────────────────────╯%s\n", cyan, reset)
	fmt.Println("Lower TCP latency can indicate a more responsive mirror, but it is not a bandwidth test. Aqua does not switch sources automatically.")
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
