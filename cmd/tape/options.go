package main

import (
	"flag"
	"fmt"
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
