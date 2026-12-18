package main

import (
	"bufio"
	"os"
	"strconv"
	"strings"
)

type aptTransaction struct {
	date, command string
	changes       []string
}

func showHistory(args []string) {
	if len(args) > 1 {
		fatal("usage: aqua history [count]")
	}
	limit := 10
	if len(args) == 1 {
		n, err := strconv.Atoi(args[0])
		if err != nil || n < 1 || n > 100 {
			fatal("history count must be between 1 and 100")
		}
		limit = n
	}
	f, err := os.Open("/var/log/apt/history.log")
	if err != nil {
		fatal("package history is unavailable: " + err.Error())
	}
	defer f.Close()
	var txs []aptTransaction
	var current *aptTransaction
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		switch {
		case strings.HasPrefix(line, "Start-Date:"):
			txs = append(txs, aptTransaction{date: strings.TrimSpace(strings.TrimPrefix(line, "Start-Date:"))})
			current = &txs[len(txs)-1]
		case current != nil && strings.HasPrefix(line, "Commandline:"):
			current.command = strings.TrimSpace(strings.TrimPrefix(line, "Commandline:"))
		case current != nil && (strings.HasPrefix(line, "Install:") || strings.HasPrefix(line, "Upgrade:") || strings.HasPrefix(line, "Remove:") || strings.HasPrefix(line, "Purge:")):
			current.changes = append(current.changes, line)
		case strings.HasPrefix(line, "End-Date:"):
			current = nil
		}
	}
	if err := scanner.Err(); err != nil {
		fatal("could not read package history: " + err.Error())
	}
	if len(txs) == 0 {
		printNotice("◷", "NO HISTORY YET", "No package transactions were found in the current history log.", yellow)
		return
	}
	start := len(txs) - limit
	if start < 0 {
		start = 0
	}
	rows := [][]uiSegment{}
	for i := len(txs) - 1; i >= start; i-- {
		t := txs[i]
		rows = append(rows, []uiSegment{{text: "  ◷  " + oneLine(sanitizeTerminal(t.date), maxInt(12, panelWidth-8)), color: cyan + bold}})
		if t.command != "" {
			rows = append(rows, []uiSegment{{text: "     " + oneLine(sanitizeTerminal(t.command), maxInt(12, panelWidth-10)), color: ice}})
		}
		for _, change := range t.changes {
			rows = append(rows, []uiSegment{{text: "     " + oneLine(sanitizeTerminal(change), maxInt(12, panelWidth-10)), color: white}})
		}
	}
	printStaticPanel("RECENT PACKAGE HISTORY", cyan, rows)
}
