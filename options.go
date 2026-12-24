package tape

import "time"

type Check int

const (
	CheckDefault Check = iota
	CheckOn
	CheckOff
)

func (c Check) enabled(fallback bool) bool {
	switch c {
	case CheckOn:
		return true
	case CheckOff:
		return false
	}
	return fallback
}

type Options struct {
	Timeout              time.Duration
	CheckScopes          Check
	CheckDuplicates      Check
	CheckAssertionsCount Check
}

func merge(options []Options) Options {
	if len(options) == 0 {
		return Options{}
	}
	return options[0]
}
