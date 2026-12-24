package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

func dashed(name string) string {
	if len(name) == 1 {
		return "-" + name
	}
	return "--" + name
}

func invalidOption(flags *flag.FlagSet, err error) string {
	_, name, found := strings.Cut(err.Error(), "flag provided but not defined: -")
	if !found {
		return fmt.Sprintf("tape: %v", err)
	}
	name = strings.TrimPrefix(name, "-")
	best, bestDistance := "", 3
	flags.VisitAll(func(f *flag.Flag) {
		if d := distance(name, f.Name); d < bestDistance {
			best, bestDistance = f.Name, d
		}
	})
	message := fmt.Sprintf("Invalid option `%s`", dashed(name))
	if best != "" {
		message += fmt.Sprintf(". Perhaps you meant `%s`", dashed(best))
	}
	return message
}

func distance(a, b string) int {
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		diagonal := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			diagonal, row[j] = row[j], min(row[j]+1, row[j-1]+1, diagonal+cost)
		}
	}
	return row[len(b)]
}

func collect(pkgs []string) ([]string, int, error) {
	cmd := exec.Command("go", append([]string{"test", "-json", "-v", "-count=1"}, pkgs...)...)
	cmd.Env = append(os.Environ(), "TAPE_COLLECT=1")
	out, runErr := cmd.Output()
	var names []string
	total := 0
	scanner := bufio.NewScanner(bytes.NewReader(out))
	scanner.Buffer(make([]byte, 64*1024), 64*1024*1024)
	for scanner.Scan() {
		var event struct{ Output string }
		if json.Unmarshal(scanner.Bytes(), &event) != nil {
			continue
		}
		if strings.Contains(event.Output, "TAPE_COLLECTED:") {
			total++
		}
		_, payload, found := strings.Cut(event.Output, "TAPE_ONLY_NAME:")
		var name string
		if found && json.Unmarshal([]byte(strings.TrimSpace(payload)), &name) == nil && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	if len(names) == 0 && total == 0 {
		return nil, 0, runErr
	}
	return names, total, nil
}
