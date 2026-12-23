package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func parseOSRelease(r io.Reader) (pretty, id, versionID string, err error) {
	values := make(map[string]string)

	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		key, value, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}

		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)

		if key == "" {
			continue
		}

		if len(value) > 0 && (value[0] == '"' || value[0] == '\'') {
			quote := value[0]

			if len(value) < 2 || value[len(value)-1] != quote {
				continue
			}

			value = value[1 : len(value)-1]

			if quote == '"' {
				value, err = strconv.Unquote(`"` + value + `"`)
				if err != nil {
					continue
				}
			}
		}

		values[key] = value
	}

	if err := scanner.Err(); err != nil {
		return "", "", "", fmt.Errorf("reading os-release: %w", err)
	}

	pretty = values["PRETTY_NAME"]
	id = values["ID"]
	versionID = values["VERSION_ID"]

	if pretty == "" {
		pretty = values["NAME"]
	}

	return pretty, id, versionID, nil
}

func readOSRelease() (pretty, id, versionID string) {
	paths := []string{
		"/etc/os-release",
		"/usr/lib/os-release",
	}

	for _, path := range paths {
		f, err := os.Open(path)
		if err != nil {
			continue
		}

		pretty, id, versionID, err = parseOSRelease(f)
		_ = f.Close()

		if err != nil {
			continue
		}

		if pretty != "" || id != "" || versionID != "" {
			if pretty == "" {
				pretty = "Unknown Linux"
			}
			if id == "" {
				id = "unknown"
			}
			if versionID == "" {
				versionID = "unknown"
			}

			return pretty, id, versionID
		}
	}

	return "Unknown Linux", "unknown", "unknown"
}
