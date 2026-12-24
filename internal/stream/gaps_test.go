package stream

import (
	"os/exec"
	"strings"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func events(input string, total int) []Event {
	var all []Event
	for e := range Parse(strings.NewReader(input), total) {
		all = append(all, e)
	}
	return all
}

func kinds(all []Event) string {
	var list []string
	for _, e := range all {
		list = append(list, e.Type)
	}
	return strings.Join(list, " ")
}

func out(test, text string) string {
	return `{"Action":"output","Package":"p","Test":"` + test + `","Output":"` + text + `\n"}` + "\n"
}

func action(name, test string) string {
	return `{"Action":"` + name + `","Package":"p","Test":"` + test + `"}` + "\n"
}

func named(test, name string) string {
	return out(test, "TAPE_BLOCK:") + out(test, `TAPE_NAME:{\"name\":\"`+name+`\",\"at\":\"a_test.go:1\",\"duplicate\":true}`)
}

func TestGaps(t *testing.T) {
	passed := events(named("T/a", "a: a")+out("T/a", `TAPE_COMMENT:{\"message\":\"hi\"}`)+out("T/a", "log")+out("T/a", `TAPE_OK:{\"message\":\"yes\"}`)+out("T/a", "TAPE_LAST:")+action("pass", "T/a")+named("T/b", "a: a")+out("T/b", `TAPE_OK:{}`)+action("pass", "T/b"), 5)
	failedTop := events(out("TestX", "boom")+action("fail", "TestX"), 1)
	fatal := events(named("T/a", "a: a")+out("T/a", `TAPE_OK:`)+action("fail", "T/a"), 1)
	empty := events(out("T/a", "TAPE_BLOCK:")+action("pass", "T/a"), 1)
	at := events(out("T/a", `TAPE:{\"message\":\"m\",\"at\":\"/x_test.go:3\"}`)+action("fail", "T/a"), 1)
	crashed := events(out("T/a", "panic: x")+out("T/a", "testing.tRunner()")+out("T/a", `\t/go/testing.go:1`)+out("T/a", "user.fn()")+`{"Action":"fail","Package":"p"}`+"\n", 1)

	Test(t, "stream: comment, output and ok of a named test", func(t *T) {
		t.Equal(kinds(passed), "test comment output test-end test test-end fail test-end")
	})
	Test(t, "stream: a duplicate points at the first one", func(t *T) {
		t.Equal(passed[6].Message, "Duplicate at file://a_test.go:1")
	})
	Test(t, "stream: a failed top level test", func(t *T) {
		t.Equal(kinds(failedTop), "unknown-fail test-end")
	})
	Test(t, "stream: a fatal after an assertion", func(t *T) {
		t.Equal(kinds(fatal), "test test-end unknown-fail test-end")
	})
	Test(t, "stream: an empty block", func(t *T) {
		t.Ok(empty[len(empty)-1].Empty)
	})
	Test(t, "stream: the location comes from the payload", func(t *T) {
		t.Equal(at[0].At, "/x_test.go:3")
	})
	Test(t, "stream: a crash keeps only user frames", func(t *T) {
		t.Equal(crashed[0].Output, "panic: x\nuser.fn()")
	})
}

func TestGapsStart(t *testing.T) {
	old := execCommand
	execCommand = func(string, ...string) *exec.Cmd {
		return exec.Command("echo", `{"Action":"fail","Package":"p"}`)
	}
	defer func() { execCommand = old }()
	called := false
	ch, _ := Start(0, func(*exec.Cmd) { called = true })
	list := ""
	for e := range ch {
		list += e.Type
	}

	Test(t, "stream: Start runs the setup", func(t *T) {
		t.Ok(called)
	})
	Test(t, "stream: Start reports a package error", func(t *T) {
		t.Equal(list, "package-error")
	})
}

func TestGapsNested(t *testing.T) {
	nested := events(out("T/a/b", `TAPE_NAME:{\"name\":\"b\"}`)+action("pass", "T/a/b"), 1)

	Test(t, "stream: a nested subtest is not counted", func(t *T) {
		t.Equal(kinds(nested), "")
	})
}

func TestGapsHooks(t *testing.T) {
	line := func(output string) string {
		return `{"Action":"output","Package":"p","Output":"` + output + `"}` + "\n"
	}
	fail := `{"Action":"fail","Package":"p"}` + "\n"
	printed := events(line(`PASS\n`)+line(`TAPE_ENDS:\n`)+line(`checked\n`)+line(`TAPE_EXIT:3\n`)+fail, 0)
	silent := events(line(`TAPE_ENDS:\n`)+line(`TAPE_EXIT:0\n`), 0)

	Test(t, "stream: the output and the code of the hooks", func(t *T) {
		t.DeepEqual(printed, []Event{
			{Type: TypeOutput, Package: "p", Output: "checked"},
			{Type: TypeExit, Package: "p", Count: 3},
		})
	})
	Test(t, "stream: a silent hook has only the code", func(t *T) {
		t.DeepEqual(silent, []Event{{Type: TypeExit, Package: "p"}})
	})
}

func TestGapsPartial(t *testing.T) {
	line := func(action, output string) string {
		return `{"Action":"` + action + `","Package":"p","Test":"TestA/a:_b","Output":"` + output + `"}` + "\n"
	}
	input := line("output", `TAPE_OK:{\"message\":\"one\"}\n`) + line("output", `TAPE_OK:{\"message\":\"two\"}\n`) + line("pass", "")

	var partial []bool
	for _, e := range events(input, 1) {
		if e.Type == TypeTestEnd {
			partial = append(partial, e.Partial)
		}
	}

	Test(t, "stream: only the last assertion ends the test case", func(t *T) {
		t.DeepEqual(partial, []bool{true, false})
	})
}
