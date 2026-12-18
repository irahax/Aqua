package main

import (
	"bufio"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type aptRepository struct {
	Types         string
	URI           string
	Suites        string
	Components    string
	SignedBy      string
	Trusted       bool
	AllowInsecure bool
	File          string
	Enabled       bool
}

// readRepositories understands both legacy .list entries and modern Deb822
// .sources stanzas. It only reads APT's existing configuration; it never edits it.
func readRepositories(includeDisabled bool) ([]aptRepository, error) {
	files := []string{"/etc/apt/sources.list"}
	for _, pattern := range []string{"/etc/apt/sources.list.d/*.list", "/etc/apt/sources.list.d/*.sources"} {
		matches, _ := filepath.Glob(pattern)
		files = append(files, matches...)
	}
	sort.Strings(files)
	var repos []aptRepository
	for _, file := range files {
		data, err := os.ReadFile(file)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read %s: %w", file, err)
		}
		var parsed []aptRepository
		if strings.HasSuffix(file, ".sources") {
			parsed = parseDeb822Repositories(string(data), file)
		} else {
			parsed = parseLegacyRepositories(string(data), file)
		}
		for _, repo := range parsed {
			if includeDisabled || repo.Enabled {
				repos = append(repos, repo)
			}
		}
	}
	sort.SliceStable(repos, func(i, j int) bool {
		if repos[i].Enabled != repos[j].Enabled {
			return repos[i].Enabled
		}
		hi, hj := repositoryHost(repos[i].URI), repositoryHost(repos[j].URI)
		if hi != hj {
			return hi < hj
		}
		if repos[i].Suites != repos[j].Suites {
			return repos[i].Suites < repos[j].Suites
		}
		if repos[i].URI != repos[j].URI {
			return repos[i].URI < repos[j].URI
		}
		return repos[i].File < repos[j].File
	})
	return repos, nil
}

func parseLegacyRepositories(content, file string) []aptRepository {
	var repos []aptRepository
	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 || (fields[0] != "deb" && fields[0] != "deb-src") {
			continue
		}
		i := 1
		options := ""
		if strings.HasPrefix(fields[i], "[") {
			for i < len(fields) {
				options += fields[i] + " "
				if strings.Contains(fields[i], "]") {
					i++
					break
				}
				i++
			}
		}
		if len(fields)-i < 2 {
			continue
		}
		repo := aptRepository{Types: fields[0], URI: fields[i], Suites: fields[i+1], Enabled: true, File: file}
		if len(fields) > i+2 {
			repo.Components = strings.Join(fields[i+2:], " ")
		}
		if options != "" {
			repo.SignedBy = optionValue(options, "signed-by")
			repo.Trusted = strings.EqualFold(optionValue(options, "trusted"), "yes") || strings.EqualFold(optionValue(options, "trusted"), "true")
			repo.AllowInsecure = strings.EqualFold(optionValue(options, "allow-insecure"), "yes") || strings.EqualFold(optionValue(options, "allow-insecure"), "true")
		}
		repos = append(repos, repo)
	}
	return repos
}

func parseDeb822Repositories(content, file string) []aptRepository {
	var repos []aptRepository
	fields := map[string]string{}
	lastKey := ""
	flush := func() {
		if len(fields) == 0 {
			return
		}
		enabled := !strings.EqualFold(strings.TrimSpace(fields["enabled"]), "no")
		types := strings.Fields(fields["types"])
		uris := strings.Fields(fields["uris"])
		suites := strings.Fields(fields["suites"])
		components := strings.Join(strings.Fields(fields["components"]), " ")
		for _, uri := range uris {
			for _, suite := range suites {
				if len(types) == 0 {
					types = []string{"deb"}
				}
				repos = append(repos, aptRepository{
					Types: strings.Join(types, " "), URI: uri, Suites: suite,
					Components: components, SignedBy: strings.Join(strings.Fields(fields["signed-by"]), " "),
					Trusted:       strings.EqualFold(strings.TrimSpace(fields["trusted"]), "yes") || strings.EqualFold(strings.TrimSpace(fields["trusted"]), "true"),
					AllowInsecure: strings.EqualFold(strings.TrimSpace(fields["allow-insecure"]), "yes") || strings.EqualFold(strings.TrimSpace(fields["allow-insecure"]), "true"),
					File:          file, Enabled: enabled,
				})
			}
		}
		fields = map[string]string{}
		lastKey = ""
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		if (strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")) && lastKey != "" {
			fields[lastKey] += " " + strings.TrimSpace(line)
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		lastKey = strings.ToLower(strings.TrimSpace(key))
		fields[lastKey] = strings.TrimSpace(value)
	}
	flush()
	return repos
}

func optionValue(options, key string) string {
	for _, option := range strings.Fields(strings.Trim(options, "[] ")) {
		name, value, ok := strings.Cut(option, "=")
		if ok && strings.EqualFold(name, key) {
			return value
		}
	}
	return ""
}

func repositoryHost(raw string) string {
	parsed, err := url.Parse(raw)
	if err == nil && parsed.Host != "" {
		return parsed.Host
	}
	return raw
}

func showRepositories(args []string) {
	includeDisabled := false
	for _, arg := range args {
		if arg == "--all" {
			includeDisabled = true
		} else {
			fatal("usage: aqua repos [--all]")
		}
	}
	repos, err := readRepositories(includeDisabled)
	if err != nil {
		fatal("could not read software sources: " + err.Error())
	}
	active := 0
	for _, repo := range repos {
		if repo.Enabled {
			active++
		}
	}
	fmt.Printf("%s╭─ 🐾 AQUA • SOFTWARE SOURCES ─────────────────────────────────────────╮%s\n", cyan+bold, reset)
	fmt.Printf("%s│%s  %s%d active%s  %s·%s  %s%d shown%s\n", blue, reset, green, active, reset, dim, reset, ice, len(repos), reset)
	if len(repos) == 0 {
		fmt.Printf("%s│%s  No software sources found.\n", blue, reset)
	}
	lastHost := ""
	for i, repo := range repos {
		host := sanitizeTerminal(repositoryHost(repo.URI))
		if host != lastHost {
			fmt.Printf("%s├─ %s%s%s\n", blue, bold+ice, host, reset)
			lastHost = host
		}
		status, statusColor := "●", green
		if !repo.Enabled {
			status, statusColor = "○", dim
		}
		fmt.Printf("%s│%s  %s%s%s %s%s%s  %s[%s]%s\n", blue, reset, statusColor, status, reset, cyan, sanitizeTerminal(repo.Suites), reset, dim, sanitizeTerminal(repo.Types), reset)
		if repo.Components != "" {
			fmt.Printf("%s│%s      %sSections:%s %s\n", blue, reset, ice, reset, sanitizeTerminal(repo.Components))
		}
		if repo.SignedBy != "" {
			fmt.Printf("%s│%s      %sTrust key:%s %s\n", blue, reset, ice, reset, oneLine(sanitizeTerminal(repo.SignedBy), 48))
		}
		fmt.Printf("%s│%s      %sFile:%s %s\n", blue, reset, dim, reset, sanitizeTerminal(repo.File))
		if i < len(repos)-1 && repositoryHost(repos[i+1].URI) == host {
			fmt.Printf("%s│%s\n", blue, reset)
		}
	}
	fmt.Printf("%s╰────────────────────────────────────────────────────────────────╯%s\n", cyan, reset)
	fmt.Printf("%sTip:%s run %saqua repos --all%s to include disabled sources.\n", yellow, reset, cyan, reset)
}
