package main

import (
	"bufio"
	"os"
	"strings"
)

// loadEnv reads KEY=value lines from path into the environment.
// Variables that are already set win. A missing file is fine.
func loadEnv(path string) {
	file, err := os.Open(path)
	if err != nil {
		return
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		key, value, ok := strings.Cut(line, "=")
		key = strings.TrimSpace(key)

		if !ok || key == "" || strings.HasPrefix(line, "#") {
			continue
		}

		value = strings.TrimSpace(value)
		if len(value) >= 2 && (value[0] == '\'' || value[0] == '"') && value[len(value)-1] == value[0] {
			value = value[1 : len(value)-1]
		}

		if _, set := os.LookupEnv(key); !set {
			_ = os.Setenv(key, value)
		}
	}
}
