package main

import (
	"errors"
	"flag"
	"testing"

	. "github.com/coderaiser/go-tape"
)

func TestOptions(t *testing.T) {
	flags := flag.NewFlagSet("x", flag.ContinueOnError)
	flags.Bool("d", false, "")
	short := invalidOption(flags, errors.New("flag provided but not defined: -e"))
	other := invalidOption(flags, errors.New("bad value"))
	_, err := collectOnly([]string{"./nope"})

	Test(t, "main: a short option gets a short hint", func(t *T) {
		t.Equal(short, "Invalid option `-e`. Perhaps you meant `-d`")
	})
	Test(t, "main: another parse error is kept", func(t *T) {
		t.Equal(other, "tape: bad value")
	})
	Test(t, "main: a failed collect is an error", func(t *T) {
		t.Ok(err != nil)
	})
}
