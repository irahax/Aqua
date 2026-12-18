package main

import (
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"path/filepath"
	"strings"
)

type aquaConfig struct {
	Theme string `json:"theme"`
}

type themeDefinition struct {
	Name, Description                                  string
	Blue, Cyan, Ice, Purple, Green, Yellow, Red, White string
}

var themeDefinitions = []themeDefinition{
	{Name: "ocean", Description: "Percent Linux blues, cyan and ice", Blue: ansi256(75), Cyan: ansi256(117), Ice: ansi256(153), Purple: ansi256(141), Green: ansi256(114), Yellow: ansi256(221), Red: ansi256(203), White: ansi256(255)},
	{Name: "sakura", Description: "soft pink, rose and lavender", Blue: ansi256(176), Cyan: ansi256(218), Ice: ansi256(225), Purple: ansi256(183), Green: ansi256(151), Yellow: ansi256(222), Red: ansi256(203), White: ansi256(255)},
	{Name: "sunset", Description: "warm orange, coral and gold", Blue: ansi256(208), Cyan: ansi256(215), Ice: ansi256(229), Purple: ansi256(176), Green: ansi256(114), Yellow: ansi256(220), Red: ansi256(196), White: ansi256(255)},
	{Name: "forest", Description: "emerald, mint and leafy green", Blue: ansi256(36), Cyan: ansi256(79), Ice: ansi256(151), Purple: ansi256(115), Green: ansi256(114), Yellow: ansi256(221), Red: ansi256(167), White: ansi256(255)},
	{Name: "lavender", Description: "violet, periwinkle and lilac", Blue: ansi256(99), Cyan: ansi256(141), Ice: ansi256(189), Purple: ansi256(177), Green: ansi256(150), Yellow: ansi256(221), Red: ansi256(203), White: ansi256(255)},
	{Name: "mono", Description: "clean grayscale with a small accent", Blue: ansi256(245), Cyan: ansi256(250), Ice: ansi256(255), Purple: ansi256(244), Green: ansi256(252), Yellow: ansi256(250), Red: ansi256(203), White: ansi256(255)},
	{Name: "graphite", Description: "quiet charcoal, steel and silver", Blue: ansi256(67), Cyan: ansi256(110), Ice: ansi256(188), Purple: ansi256(103), Green: ansi256(108), Yellow: ansi256(179), Red: ansi256(167), White: ansi256(252)},
	{Name: "nord", Description: "arctic blue, frost and muted aurora", Blue: ansi256(110), Cyan: ansi256(109), Ice: ansi256(189), Purple: ansi256(139), Green: ansi256(108), Yellow: ansi256(179), Red: ansi256(167), White: ansi256(255)},
	{Name: "espresso", Description: "roasted coffee, caramel and cream", Blue: ansi256(130), Cyan: ansi256(180), Ice: ansi256(223), Purple: ansi256(137), Green: ansi256(108), Yellow: ansi256(179), Red: ansi256(167), White: ansi256(230)},
	{Name: "mint", Description: "fresh mint, sea glass and soft green", Blue: ansi256(37), Cyan: ansi256(122), Ice: ansi256(195), Purple: ansi256(151), Green: ansi256(120), Yellow: ansi256(186), Red: ansi256(167), White: ansi256(255)},
	{Name: "dracula", Description: "deep violet, electric pink and cool cyan", Blue: ansi256(141), Cyan: ansi256(117), Ice: ansi256(255), Purple: ansi256(212), Green: ansi256(84), Yellow: ansi256(228), Red: ansi256(203), White: ansi256(255)},
}

var activeConfig = aquaConfig{Theme: "ocean"}
var activeConfigPath string
var blue, cyan, ice, purple, green, yellow, red, white string
var borderPalette []string

func ansi256(n int) string { return fmt.Sprintf("\033[38;5;%dm", n) }

func initializeAquaConfig() bool {
	path, err := aquaConfigPath()
	if err != nil {
		applyTheme("ocean")
		return false
	}
	activeConfigPath = path
	data, readErr := os.ReadFile(path)
	firstRun := os.IsNotExist(readErr)
	if readErr == nil {
		if err := json.Unmarshal(data, &activeConfig); err != nil {
			activeConfig = aquaConfig{Theme: "ocean"}
		}
	} else if firstRun {
		activeConfig = aquaConfig{Theme: "ocean"}
	}
	if !knownTheme(activeConfig.Theme) {
		activeConfig.Theme = "ocean"
	}
	applyTheme(activeConfig.Theme)
	if firstRun && !(os.Geteuid() == 0 && os.Getenv("SUDO_USER") != "" && os.Getenv("SUDO_USER") != "root") {
		if err := saveAquaConfig(); err != nil {
			fmt.Fprintf(os.Stderr, "%sAqua:%s couldn't save your first-run settings: %v\n", yellow, reset, err)
		}
	}
	return firstRun
}

func aquaConfigPath() (string, error) {
	if os.Geteuid() == 0 && os.Getenv("SUDO_USER") != "" && os.Getenv("SUDO_USER") != "root" {
		if u, err := user.Lookup(os.Getenv("SUDO_USER")); err == nil {
			return filepath.Join(u.HomeDir, ".config", "aqua", "config.json"), nil
		}
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "aqua", "config.json"), nil
}

func saveAquaConfig() error {
	if activeConfigPath == "" {
		path, err := aquaConfigPath()
		if err != nil {
			return err
		}
		activeConfigPath = path
	}
	// Never write into a caller-owned home directory as root. The invoking
	// user's config may be read under sudo, but preferences must be changed
	// from an unprivileged Aqua process to avoid symlink/ownership hazards.
	if os.Geteuid() == 0 && os.Getenv("SUDO_USER") != "" && os.Getenv("SUDO_USER") != "root" {
		return fmt.Errorf("run 'aqua theme set' without sudo; Aqua does not write user preferences as root")
	}
	if err := os.MkdirAll(filepath.Dir(activeConfigPath), 0700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(activeConfig, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(activeConfigPath), ".config-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(append(data, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, 0600); err != nil {
		return err
	}
	if err := os.Rename(tmpName, activeConfigPath); err != nil {
		return err
	}

	return nil
}

func knownTheme(name string) bool {
	for _, theme := range themeDefinitions {
		if theme.Name == name {
			return true
		}
	}
	return false
}

func applyTheme(name string) {
	for _, theme := range themeDefinitions {
		if theme.Name == name {
			blue, cyan, ice, purple = theme.Blue, theme.Cyan, theme.Ice, theme.Purple
			green, yellow, red, white = theme.Green, theme.Yellow, theme.Red, theme.White
			borderPalette = []string{theme.Blue, theme.Cyan, theme.Ice, theme.Purple, theme.Cyan, theme.Blue}
			return
		}
	}
}

func themeCommand(args []string) {
	if len(args) == 0 || args[0] == "list" {
		rows := [][]uiSegment{{{text: "  Pick a look for Aqua. Your choice is saved for next time.", color: ice}}}
		for _, theme := range themeDefinitions {
			mark, c := "  ", dim
			if theme.Name == activeConfig.Theme {
				mark, c = "  ✓  ", green+bold
			}
			rows = append(rows, []uiSegment{
				{text: mark, color: c},
				{text: fmt.Sprintf("%-10s", theme.Name), color: cyan + bold},
				{text: theme.Description + "  ", color: ice},
				{text: "●●", color: theme.Blue},
				{text: "●●", color: theme.Cyan},
				{text: "●●", color: theme.Purple},
			})
		}
		rows = append(rows, []uiSegment{{text: "  Change it with: aqua theme set <name>", color: yellow}})
		printStaticPanel("YOUR THEMES  ·  CURRENT: "+stringsUpper(activeConfig.Theme), cyan, rows)
		return
	}
	if args[0] == "reset" {
		if len(args) != 1 {
			fatal("usage: aqua theme reset")
		}
		activeConfig.Theme = "ocean"
		applyTheme(activeConfig.Theme)
		if err := saveAquaConfig(); err != nil {
			fatal("could not reset your theme: " + err.Error())
		}
		printNotice("↺", "THEME RESET", "Aqua is back to the default ocean theme.", green)
		return
	}
	if args[0] != "set" || len(args) != 2 {
		fatal("usage: aqua theme [list|set <name>|reset]")
	}
	name := strings.ToLower(args[1])
	if !knownTheme(name) {
		fmt.Fprintf(os.Stderr, "%sAqua:%s theme %q wasn't found. Try 'aqua theme list'.\n", red, reset, name)
		os.Exit(2)
	}
	if os.Geteuid() == 0 && os.Getenv("SUDO_USER") != "" && os.Getenv("SUDO_USER") != "root" {
		fatal("run 'aqua theme set " + name + "' without sudo so your user settings stay safely owned by you")
	}
	activeConfig.Theme = name
	applyTheme(name)
	if err := saveAquaConfig(); err != nil {
		fatal("could not save your theme: " + err.Error())
	}
	printNotice("✦", "THEME UPDATED", "Aqua is now wearing the "+name+" theme.", green)
}

func stringsUpper(s string) string {
	if s == "" {
		return s
	}
	b := []byte(s)
	if b[0] >= 'a' && b[0] <= 'z' {
		b[0] -= 'a' - 'A'
	}
	return string(b)
}

func showWelcome() {
	rows := [][]uiSegment{
		{{text: "  ᓚᘏᗢ", color: cyan + bold}, {text: "  Welcome to your new package sidekick!", color: white + bold}},
		{{text: "  ✦  A softer, prettier way to manage Debian packages.", color: ice}},
		{{text: "  ◈  Type aqua help to explore your commands.", color: ice}},
		{{text: "  ◉  Pick a color mood with aqua theme list.", color: ice}},
		{{text: "  /•᷅‎‎•᷄\\੭  Let's make your terminal feel like home.", color: purple + bold}},
	}
	printStaticPanel("WELCOME TO AQUA", cyan, rows)
}

func init() { applyTheme("ocean") }
