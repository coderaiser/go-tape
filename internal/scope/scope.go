package scope

import "regexp"

var defined = regexp.MustCompile(`^.*[\w\-/\s]+:.*`)

func Valid(name string) bool {
	return defined.MatchString(name)
}
