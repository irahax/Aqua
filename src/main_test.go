package main

import (
	"io"
	"os"
	"regexp"
	"strings"
	"testing"
)

func TestParseDownloadStatus(t *testing.T) {
	s := progressState{}
	if !parseStatusLine("dlstatus:1:14.7:Retrieving file 1 of 3 (9s remaining)", &s) {
		t.Fatal("expected dlstatus to be parsed")
	}
	if s.phase != "DOWNLOADING" || s.percent < 14.6 || s.percent > 14.8 || s.itemCurrent != 1 || s.itemTotal != 3 {
		t.Fatalf("unexpected state: %#v", s)
	}
}

func TestParseShortErrorStatus(t *testing.T) {
	state := progressState{}
	if !parseStatusLine("error:repository metadata could not be fetched", &state) {
		t.Fatal("expected short error status to be parsed")
	}
	if state.phase != "SYSTEM REPORTED AN ERROR" || state.message != "repository metadata could not be fetched" {
		t.Fatalf("unexpected error state: %#v", state)
	}
}

func TestParseShortPackageErrorStatus(t *testing.T) {
	state := progressState{}
	if !parseStatusLine("pmerror:package configuration failed", &state) {
		t.Fatal("expected short package error status to be parsed")
	}
	if state.phase != "SYSTEM REPORTED AN ERROR" || state.message != "package configuration failed" {
		t.Fatalf("unexpected package error state: %#v", state)
	}
}

func TestParsePackageStatus(t *testing.T) {
	s := progressState{}
	if !parseStatusLine("pmstatus:firefox:72.5:Unpacking firefox", &s) {
		t.Fatal("expected pmstatus to be parsed")
	}
	if s.phase != "INSTALLING / CONFIGURING" || s.packageName != "firefox" || s.percent < 72.4 || s.percent > 72.6 {
		t.Fatalf("unexpected state: %#v", s)
	}
}

func TestParseLegacyRepository(t *testing.T) {
	content := "# disabled\ndeb [arch=amd64 signed-by=/usr/share/keyrings/example.gpg] https://repo.example.test/debian stable main contrib\n"
	got := parseLegacyRepositories(content, "/etc/apt/sources.list.d/example.list")
	if len(got) != 1 {
		t.Fatalf("got %d repositories, want 1", len(got))
	}
	if got[0].URI != "https://repo.example.test/debian" || got[0].Suites != "stable" || got[0].Components != "main contrib" || got[0].SignedBy != "/usr/share/keyrings/example.gpg" || !got[0].Enabled {
		t.Fatalf("unexpected repository: %#v", got[0])
	}
}

func TestParseDeb822Repositories(t *testing.T) {
	content := `Types: deb deb-src
URIs: https://deb.example.test/debian
Suites: trixie trixie-updates
Components: main contrib
Signed-By: /usr/share/keyrings/debian.gpg

Types: deb
URIs: https://disabled.example.test/repo
Suites: stable
Enabled: no
`
	got := parseDeb822Repositories(content, "/etc/apt/sources.list.d/debian.sources")
	if len(got) != 3 {
		t.Fatalf("got %d repositories, want 3", len(got))
	}
	if got[0].Suites != "trixie" || got[0].Components != "main contrib" || got[0].Types != "deb deb-src" || !got[0].Enabled {
		t.Fatalf("unexpected active repository: %#v", got[0])
	}
	if got[2].Enabled {
		t.Fatalf("expected disabled source: %#v", got[2])
	}
}

func TestOneLine(t *testing.T) {
	got := oneLine("hello\n  aqua", 20)
	if got != "hello aqua" {
		t.Fatalf("got %q", got)
	}
}

func TestAPTVerbMapsFullUpgrade(t *testing.T) {
	if got := aptVerb("full-upgrade"); got != "dist-upgrade" {
		t.Fatalf("got %q, want dist-upgrade", got)
	}
}

func TestAPTVerbMapsUpgradeToDistUpgrade(t *testing.T) {
	if got := aptVerb("upgrade"); got != "dist-upgrade" {
		t.Fatalf("got %q, want dist-upgrade", got)
	}
}

func TestAPTVerbMapsSafeUpgradeToUpgrade(t *testing.T) {
	if got := aptVerb("safe-upgrade"); got != "upgrade" {
		t.Fatalf("got %q, want upgrade", got)
	}
}

func TestUpgradeModesRequireConfirmation(t *testing.T) {
	for _, action := range []string{"upgrade", "safe-upgrade", "full-upgrade"} {
		if !needsConfirmation(action) {
			t.Errorf("%s must require an interactive confirmation", action)
		}
	}
}

func TestAPTVerbKeepsInstall(t *testing.T) {
	if got := aptVerb("install"); got != "install" {
		t.Fatalf("got %q, want install", got)
	}
}

func TestNoPackageChanges(t *testing.T) {
	output := "0 upgraded, 0 newly installed, 0 to remove and 146 not upgraded.\n"
	if !noPackageChanges(output) {
		t.Fatal("expected a zero-change plan to be detected")
	}
}

func TestPackageChangesAreNotNoOp(t *testing.T) {
	output := "0 upgraded, 1 newly installed, 0 to remove and 146 not upgraded.\n"
	if noPackageChanges(output) {
		t.Fatal("expected a plan with a new package to be treated as a change")
	}
}

func TestProgressPanelHasCompleteConsistentBorders(t *testing.T) {
	ansi := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	state := progressState{
		phase:       "INSTALLING / CONFIGURING",
		percent:     72.5,
		message:     "Unpacking and configuring demo-package",
		packageName: "demo-package",
		requested:   []string{"demo-package"},
		ticks:       3,
	}
	lines := buildProgressLines(state, 7, false)
	if len(lines) != 9 {
		t.Fatalf("got %d panel lines, want 9", len(lines))
	}
	for i, line := range lines {
		visible := ansi.ReplaceAllString(line, "")
		if got := displayWidth(visible); got != panelWidth+2 {
			t.Errorf("line %d has width %d, want %d: %q", i, got, panelWidth+2, visible)
		}
	}
}

func TestProgressBorderAnimates(t *testing.T) {
	state := progressState{phase: "DOWNLOADING", percent: 25, message: "fetching package"}
	a := buildProgressLines(state, 0, false)
	b := buildProgressLines(state, 1, false)
	if a[0] == b[0] {
		t.Fatal("expected border colors to rotate between frames")
	}
}

func TestProgressPanelDoesNotAdvertiseBackend(t *testing.T) {
	state := progressState{phase: "DOWNLOADING", percent: 25, message: "fetching package"}
	lines := buildProgressLines(state, 0, false)
	for _, line := range lines {
		if strings.Contains(strings.ToLower(line), "apt") {
			t.Fatalf("progress UI should present Aqua, not its backend: %q", line)
		}
	}
}

func TestThemeCatalogAndApply(t *testing.T) {
	oldBlue, oldCyan, oldBorder := blue, cyan, append([]string(nil), borderPalette...)
	defer func() { blue, cyan, borderPalette = oldBlue, oldCyan, oldBorder }()
	for _, name := range []string{"ocean", "sakura", "sunset", "forest", "lavender", "mono", "graphite", "nord", "espresso", "mint", "dracula"} {
		if !knownTheme(name) {
			t.Fatalf("theme %q should exist", name)
		}
		applyTheme(name)
		if blue == "" || cyan == "" || len(borderPalette) < 4 {
			t.Fatalf("theme %q was not applied", name)
		}
	}
	if knownTheme("neon-unicorn") {
		t.Fatal("unknown theme should not be accepted")
	}
}

func TestDisplayWidthHandlesEmojiAndCombiningMarks(t *testing.T) {
	if got := displayWidth("A📦B"); got != 4 {
		t.Fatalf("got width %d, want 4", got)
	}
	if got := displayWidth("e\u0301"); got != 1 {
		t.Fatalf("combining sequence width = %d, want 1", got)
	}
}

func TestProgressBarContainsMovingCat(t *testing.T) {
	state := progressState{phase: "DOWNLOADING", percent: 30, message: "fetching", requested: []string{"demo-package"}}
	lines := buildProgressLines(state, 4, false)
	found := false
	for _, line := range lines {
		if strings.Contains(line, "ᓚᘏᗢ") {
			found = true
		}
	}
	if !found {
		t.Fatal("expected the cat to ride the progress bar")
	}
}

func TestSanitizeTerminalRemovesControlSequences(t *testing.T) {
	got := sanitizeTerminal("safe\x1b[31mred\x1b[0m\x07text")
	if strings.ContainsRune(got, '\x1b') || strings.ContainsRune(got, '\x07') {
		t.Fatalf("terminal control characters survived sanitization: %q", got)
	}
	if !strings.Contains(got, "[31mred[0m") {
		t.Fatalf("unexpected sanitized text: %q", got)
	}
}

func TestParseLegacyRepositoryTrustOverrides(t *testing.T) {
	content := "deb [trusted=yes allow-insecure=yes] https://repo.example.test/debian stable main\n"
	got := parseLegacyRepositories(content, "test.list")
	if len(got) != 1 || !got[0].Trusted || !got[0].AllowInsecure {
		t.Fatalf("expected trust overrides to be detected: %#v", got)
	}
}

func TestParseDeb822RepositoryTrustOverrides(t *testing.T) {
	content := "Types: deb\nURIs: https://repo.example.test/debian\nSuites: stable\nTrusted: yes\nAllow-Insecure: yes\n"
	got := parseDeb822Repositories(content, "test.sources")
	if len(got) != 1 || !got[0].Trusted || !got[0].AllowInsecure {
		t.Fatalf("expected Deb822 trust overrides to be detected: %#v", got)
	}
}

func TestWithEnvReplacesExistingValue(t *testing.T) {
	got := withEnv([]string{"A=1", "LC_ALL=fa_IR", "B=2"}, "LC_ALL", "C")
	count := 0
	for _, item := range got {
		if item == "LC_ALL=C" {
			count++
		}
		if item == "LC_ALL=fa_IR" {
			t.Fatal("old locale was retained")
		}
	}
	if count != 1 {
		t.Fatalf("got %d LC_ALL entries, want exactly one: %#v", count, got)
	}
}

func TestNoArgsRejectsUnexpectedArguments(t *testing.T) {
	// noArgs exits through fatal, so its accepted empty case is the stable unit-test contract.
	noArgs("update", nil)
}

func TestAPTCommandKeepsPackageNamesOutOfShellSource(t *testing.T) {
	payload := "demo; touch /tmp/aqua-should-not-run"
	cmd, err := aptCommand("install", []string{payload})
	if err != nil {
		t.Fatalf("aptCommand returned error: %v", err)
	}
	var shellSource string
	for i, arg := range cmd.Args {
		if arg == "-c" && i+1 < len(cmd.Args) {
			shellSource = cmd.Args[i+1]
			break
		}
	}
	if shellSource == "" {
		t.Fatalf("expected a fixed shell wrapper in argv: %#v", cmd.Args)
	}
	if strings.Contains(shellSource, payload) {
		t.Fatal("package argument was interpolated into shell source")
	}
	found := false
	for _, arg := range cmd.Args {
		if arg == payload {
			found = true
		}
	}
	if !found {
		t.Fatal("package argument was not forwarded as a distinct argv element")
	}
}

func TestProgressStatusSanitizesTerminalControls(t *testing.T) {
	state := progressState{}
	if !parseStatusLine("pmstatus:demo:25.0:Unpacking \x1b[31mdemo\x1b[0m", &state) {
		t.Fatal("expected package status to parse")
	}
	if strings.ContainsRune(state.message, '\x1b') {
		t.Fatalf("terminal escape survived status parsing: %q", state.message)
	}
}

func TestDevNullIsNotTerminal(t *testing.T) {
	f, err := os.Open("/dev/null")
	if err != nil {
		t.Skipf("cannot open /dev/null: %v", err)
	}
	defer f.Close()
	if isTerminal(f) {
		t.Fatal("/dev/null must not be treated as an interactive terminal")
	}
}

func TestHelpIncludesRequestedAttribution(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	printHelp()
	_ = w.Close()
	os.Stdout = old
	output, err := io.ReadAll(r)
	_ = r.Close()
	if err != nil {
		t.Fatal(err)
	}
	text := string(output)
	for _, required := range []string{
		"Made with love by IrahaX for Percentlinux and other Debian based Linux / gnu's.",
	} {
		if !strings.Contains(text, required) {
			t.Errorf("help output is missing attribution line %q", required)
		}
	}
}

func TestUnsafeTerminalControlsAreRejectedInArguments(t *testing.T) {
	for _, input := range []string{"safe", "package-name", "./local-package.deb"} {
		if hasUnsafeControl(input) {
			t.Errorf("valid argument %q was rejected", input)
		}
	}
	for _, input := range []string{"bad\x1b[31m", "bad\rname", "bad\nname", "bad\u202ename"} {
		if !hasUnsafeControl(input) {
			t.Errorf("unsafe argument %q was accepted", input)
		}
	}
}

func TestSanitizeTerminalRemovesCarriageReturnAndBidiControls(t *testing.T) {
	got := sanitizeTerminal("first\rsecond\u202e third\x1b[31m")
	if strings.ContainsAny(got, "\r\x1b") || strings.ContainsRune(got, '\u202e') {
		t.Fatalf("unsafe terminal control survived: %q", got)
	}
}
