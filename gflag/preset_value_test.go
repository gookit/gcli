package gflag_test

import (
	"testing"

	"github.com/gookit/gcli/v3/gflag"
	"github.com/gookit/goutil/x/assert"
)

func TestFloatAndUintOptionsKeepFieldValue(t *testing.T) {
	opts := struct {
		Rate  float64 `flag:"name=rate"`
		Port  uint    `flag:"name=port"`
		Size  uint64  `flag:"name=size"`
		Ratio float64 `flag:"name=ratio;default=1.5"`
		Limit uint    `flag:"name=limit;default=7"`
		Max   uint64  `flag:"name=max;default=9"`
	}{Rate: 0.5, Port: 8080, Size: 1024, Ratio: 0.5, Limit: 1, Max: 1}

	p := gflag.New("preset")
	assert.NoErr(t, p.FromStruct(&opts))
	assert.Eq(t, "0.5", p.LookupFlag("rate").DefValue)
	assert.Eq(t, "8080", p.LookupFlag("port").DefValue)
	assert.Eq(t, "1024", p.LookupFlag("size").DefValue)
	assert.NoErr(t, p.Parse(nil))

	assert.Eq(t, 0.5, opts.Rate)
	assert.Eq(t, uint(8080), opts.Port)
	assert.Eq(t, uint64(1024), opts.Size)
	// a set default still wins
	assert.Eq(t, 1.5, opts.Ratio)
	assert.Eq(t, uint(7), opts.Limit)
	assert.Eq(t, uint64(9), opts.Max)

	assert.NoErr(t, p.Parse([]string{"--rate", "2", "--port", "81", "--size", "3"}))
	assert.Eq(t, 2.0, opts.Rate)
	assert.Eq(t, uint(81), opts.Port)
	assert.Eq(t, uint64(3), opts.Size)
}
