package gflag_test

import (
	"testing"
	"time"

	"github.com/gookit/gcli/v3/gflag"
	"github.com/gookit/goutil/x/assert"
)

func TestDurationOptionDefaultString(t *testing.T) {
	t.Setenv("GCLI_WAIT_TEST", "2m")
	opts := struct {
		Wait time.Duration `flag:"name=wait;default=5s"`
		Env  time.Duration `flag:"name=env;default=${GCLI_WAIT_TEST}"`
		Raw  time.Duration `flag:"name=raw;default=300"`
	}{}

	p := gflag.New("duration")
	assert.NoErr(t, p.FromStruct(&opts))
	assert.NoErr(t, p.Parse(nil))

	assert.Eq(t, 5*time.Second, opts.Wait)
	assert.Eq(t, 2*time.Minute, opts.Env)
	assert.Eq(t, 300*time.Nanosecond, opts.Raw) // a bare number stays nanoseconds
	assert.Eq(t, "5s", p.LookupFlag("wait").DefValue)
}

func TestDurationOptionKeepsFieldValue(t *testing.T) {
	opts := struct {
		Keep     time.Duration `flag:"name=keep"`
		Tagged   time.Duration `flag:"name=tagged;default=5s"`
		FromArgs time.Duration `flag:"name=from-args"`
	}{Keep: 3 * time.Second, Tagged: 3 * time.Second, FromArgs: 3 * time.Second}

	p := gflag.New("duration")
	assert.NoErr(t, p.FromStruct(&opts))
	assert.Eq(t, "3s", p.LookupFlag("keep").DefValue)
	assert.NoErr(t, p.Parse([]string{"--from-args", "1m"}))

	assert.Eq(t, 3*time.Second, opts.Keep)
	assert.Eq(t, 5*time.Second, opts.Tagged) // a set default still wins
	assert.Eq(t, time.Minute, opts.FromArgs)
}
