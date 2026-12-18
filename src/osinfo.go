package main

import (
	"bufio"
	"os"
	"strings"
)

func readOSRelease() (pretty, id, versionID string) {
	for _, path := range []string{"/etc/os-release", "/usr/lib/os-release"} {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		values := map[string]string{}
		scanner := bufio.NewScanner(f)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			key, value, ok := strings.Cut(line, "=")
			if !ok {
				continue
			}
			value = strings.TrimSpace(value)
			value = strings.Trim(value, "\"'")
			values[key] = value
		}
		_ = f.Close()
		if len(values) == 0 {
			continue
		}
		pretty, id, versionID = values["PRETTY_NAME"], values["ID"], values["VERSION_ID"]
		if pretty == "" {
			pretty = values["NAME"]
		}
		return
	}
	return "Unknown Linux", "unknown", "unknown"
}
