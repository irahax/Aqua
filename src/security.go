package main

import (
	"bufio"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
)

var insecureAPTValue = regexp.MustCompile(`(?i)^\s*[^\s]+\s+"?(true|yes|1)"?\s*;`)

func securityAudit() {
	fmt.Printf("%sAQUA SECURITY REVIEW%s\n", bold+cyan, reset)
	out, err := exec.Command("apt-config", "dump").Output()
	if err != nil {
		fatal("could not inspect package-manager security settings: " + err.Error())
	}
	unsafeKeys := []string{
		"APT::Get::AllowUnauthenticated",
		"Acquire::AllowInsecureRepositories",
		"Acquire::AllowDowngradeToInsecureRepositories",
	}
	unsafe := map[string]bool{}
	scanner := bufio.NewScanner(strings.NewReader(string(out)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		for _, key := range unsafeKeys {
			if strings.HasPrefix(strings.ToLower(line), strings.ToLower(key)+" ") && insecureAPTValue.MatchString(line) {
				unsafe[key] = true
			}
		}
	}
	for _, key := range unsafeKeys {
		if unsafe[key] {
			fmt.Printf("  %s⚠%s %s is enabled\n", red, reset, key)
		} else {
			fmt.Printf("  %s✓%s %s is not enabled\n", green, reset, key)
		}
	}
	repos, repoErr := readRepositories(false)
	if repoErr != nil {
		fmt.Printf("  %s!%s Could not inspect source trust options: %s\n", yellow, reset, sanitizeTerminal(repoErr.Error()))
	} else {
		foundOverride := false
		for _, repo := range repos {
			if repo.Trusted || repo.AllowInsecure {
				foundOverride = true
				fmt.Printf("  %s⚠%s Insecure trust override in %s (%s)\n", red, reset, sanitizeTerminal(repo.File), sanitizeTerminal(repositoryHost(repo.URI)))
			}
		}
		if !foundOverride {
			fmt.Printf("  %s✓%s No active source has trusted=yes or allow-insecure enabled.\n", green, reset)
		}
	}
	fmt.Println("  Package signatures and repository authentication are handled by the system package tools.")
	fmt.Println("  This review is a configuration check, not a full system security audit.")
}
