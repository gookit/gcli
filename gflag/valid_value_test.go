package gflag

import (
	"flag"
	"testing"

	"github.com/gookit/goutil/x/assert"
)

func TestValidValueBoolFlag(t *testing.T) {
	fs := NewFlagSet("test", flag.ContinueOnError)
	var verbose bool
	var validated string
	fs.Var(&ValidValue{
		Value: newBoolValue(false, &verbose),
		Validator: func(s string) error {
			validated = s
			return nil
		},
	}, "verbose", "")

	assert.NoErr(t, fs.Parse([]string{"--verbose", "input.txt"}))
	assert.True(t, verbose)
	assert.Eq(t, "true", validated)
	assert.Eq(t, []string{"input.txt"}, fs.Args())
}

func TestValidValueStringFlag(t *testing.T) {
	fs := NewFlagSet("test", flag.ContinueOnError)
	var out string
	fs.Var(&ValidValue{Value: newStringValue("", &out)}, "out", "")

	assert.NoErr(t, fs.Parse([]string{"--out", "result.txt"}))
	assert.Eq(t, "result.txt", out)
}
