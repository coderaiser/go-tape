package stream

import (
	"strings"
	"testing"

	tapeast "github.com/coderaiser/go-tape/internal/ast"
)

func TestStreamKnownDuplicate(t *testing.T) {
	line := func(action, test, output string) string {
		return `{"Action":"` + action + `","Package":"p","Test":"` + test + `","Output":"` + output + `"}` + "\n"
	}
	run := func(test, at string) string {
		return line("output", test, `TAPE_NAME:{\"name\":\"a: b\",\"at\":\"`+at+`\",\"duplicate\":true}`) + line("pass", test, "")
	}
	source := run("TestA/a:_b", "a_test.go:1") + run("TestB/a:_b", "a_test.go:2")
	ch := make(chan Event)
	go parse(strings.NewReader(source), 2, map[string]tapeast.Duplicate{"a: b": {First: "a_test.go:1", Second: "a_test.go:2"}}, ch)

	var failed []string
	for e := range ch {
		if e.Type == TypeFail {
			failed = append(failed, e.At)
		}
	}

	if len(failed) != 1 || failed[0] != "a_test.go:2" {
		t.Fatal(failed)
	}
}
