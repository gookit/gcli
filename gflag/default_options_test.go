package gflag_test

import (
	"fmt"
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/gookit/gcli/v3/gflag"
	"github.com/gookit/goutil/x/assert"
)

func TestPointerOptionsUseConfiguredDefaults(t *testing.T) {
	for _, fromEnv := range []bool{false, true} {
		t.Run(fmt.Sprintf("fromEnv=%v", fromEnv), func(t *testing.T) {
			withDefault := func(name string, value any) gflag.CliOptFn {
				if fromEnv {
					t.Setenv("GCLI_DEFAULT_TEST_"+name, fmt.Sprint(value))
					return gflag.WithDefault("${GCLI_DEFAULT_TEST_" + name + "}")
				}
				return gflag.WithDefault(value)
			}
			p := gflag.New("defaults")
			b := p.Bool("boolean", "", false, "", withDefault("BOOL", true))
			i := p.Int("integer", "", 1, "", withDefault("INT", 7))
			i64 := p.Int64("integer64", "", 1, "", withDefault("INT64", int64(1<<63-1)))
			u := p.Uint("unsigned", "", 1, "", withDefault("UINT", ^uint(0)))
			u64 := p.Uint64("unsigned64", "", 1, "", withDefault("UINT64", ^uint64(0)))
			s := p.Str("string", "", "base", "", withDefault("STRING", "override"))
			plainUint := p.Uint("plain-unsigned", "", ^uint(0), "")
			plainUint64 := p.Uint64("plain-unsigned64", "", ^uint64(0), "")
			var boundUint uint
			var boundUint64 uint64
			var boundInt64 int64
			var boundDuration time.Duration
			p.UintOpt(&boundUint, "bound-unsigned", "", 1, "", withDefault("BOUND_UINT", ^uint(0)))
			p.Uint64Opt(&boundUint64, "bound-unsigned64", "", 1, "", withDefault("BOUND_UINT64", ^uint64(0)))
			p.Int64Opt(&boundInt64, "bound-integer64", "", 1, "", withDefault("BOUND_INT64", int64(1<<63-1)))
			p.DurationOpt(&boundDuration, "bound-duration", "", 1, "", withDefault("BOUND_DURATION", int64(1<<63-1)))
			assert.NoErr(t, p.Parse(nil))
			assert.Eq(t, true, *b)
			assert.Eq(t, 7, *i)
			assert.Eq(t, int64(1<<63-1), *i64)
			assert.Eq(t, ^uint(0), *u)
			assert.Eq(t, ^uint64(0), *u64)
			assert.Eq(t, "override", *s)
			assert.Eq(t, ^uint(0), *plainUint)
			assert.Eq(t, ^uint64(0), *plainUint64)
			assert.Eq(t, ^uint(0), boundUint)
			assert.Eq(t, ^uint64(0), boundUint64)
			assert.Eq(t, int64(1<<63-1), boundInt64)
			assert.Eq(t, time.Duration(1<<63-1), boundDuration)
			assert.NoErr(t, p.Parse([]string{"--boolean=false", "--integer=0", "--integer64=0", "--unsigned=0", "--unsigned64=0"}))
			assert.False(t, *b)
			assert.Eq(t, 0, *i)
			assert.Eq(t, int64(0), *i64)
			assert.Eq(t, uint(0), *u)
			assert.Eq(t, uint64(0), *u64)
		})
	}
}

func TestUnsignedDefaultsPreserveConversions(t *testing.T) {
	for _, tc := range []struct {
		value string
		want  uint64
	}{{" 42 ", 42}, {"010", 10}, {"+42", 42}, {"1.6", 1}, {"-1", ^uint64(0)}} {
		t.Run(tc.value, func(t *testing.T) {
			p := gflag.New("defaults")
			var u uint
			var u64 uint64
			p.UintOpt(&u, "unsigned", "", 1, "", gflag.WithDefault(tc.value))
			p.Uint64Opt(&u64, "unsigned64", "", 1, "", gflag.WithDefault(tc.value))
			assert.NoErr(t, p.Parse(nil))
			assert.Eq(t, uint(tc.want), u)
			assert.Eq(t, tc.want, u64)
		})
	}
}

func TestUnsignedDefaultsRejectOverflow(t *testing.T) {
	for _, value := range []any{"18446744073709551616", "+18446744073709551616", "18446744073709551616.0", float32(0x1p64), float64(0x1p64), math.Inf(1), math.NaN()} {
		p := gflag.New("overflow")
		var boundUint uint
		var boundUint64 uint64
		u := p.Uint("unsigned", "", 9, "", gflag.WithDefault(value))
		u64 := p.Uint64("unsigned64", "", 9, "", gflag.WithDefault(value))
		p.UintOpt(&boundUint, "bound-unsigned", "", 9, "", gflag.WithDefault(value))
		p.Uint64Opt(&boundUint64, "bound-unsigned64", "", 9, "", gflag.WithDefault(value))
		assert.NoErr(t, p.Parse(nil))
		assert.Eq(t, uint(0), *u, "input %v", value)
		assert.Eq(t, uint64(0), *u64, "input %v", value)
		assert.Eq(t, uint(0), boundUint, "input %v", value)
		assert.Eq(t, uint64(0), boundUint64, "input %v", value)
	}
	if strconv.IntSize == 32 {
		for _, value := range []any{"4294967297", uint64(4294967297)} {
			p := gflag.New("native-overflow")
			var boundUint uint
			u := p.Uint("unsigned", "", 9, "", gflag.WithDefault(value))
			p.UintOpt(&boundUint, "bound-unsigned", "", 9, "", gflag.WithDefault(value))
			assert.NoErr(t, p.Parse(nil))
			assert.Eq(t, uint(0), *u)
			assert.Eq(t, uint(0), boundUint)
		}
	}
}

func TestUnsignedDefaultsAcceptPositiveForms(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  uint64
	}{
		{"+18446744073709551615", ^uint64(0)},
		{"+42", 42},
		// a number written as a string truncates like the same float value does:
		// "1.6" and float64(1.6) must not give a different default.
		{"+1.6", 1},
		{"1.6", 1},
		{float32(1.6), 1},
		{float64(1.6), 1},
	} {
		p := gflag.New("positive-default")
		var bound uint64
		value := p.Uint64("unsigned64", "", 9, "", gflag.WithDefault(tc.value))
		p.Uint64Opt(&bound, "bound", "", 9, "", gflag.WithDefault(tc.value))
		assert.NoErr(t, p.Parse(nil))
		assert.Eq(t, tc.want, *value, "input %v", tc.value)
		assert.Eq(t, tc.want, bound, "input %v", tc.value)
	}
}

func TestInt64DefaultsFollowTheUnsignedRules(t *testing.T) {
	for _, tc := range []struct {
		value any
		want  int64
	}{
		{"42", 42},
		{"-42", -42},
		{"9223372036854775807", math.MaxInt64},
		// an integer string that does not fit becomes 0, it used to wrap to MinInt64
		{"9223372036854775808", 0},
		{"-9223372036854775809", 0},
		// a decimal string truncates like a float default, and 0 when out of range
		{"1.6", 1},
		{"-1.6", -1},
		{"9223372036854775806.9", 0},
	} {
		p := gflag.New("int64-default")
		var bound int64
		v := p.Int64("signed", "", 9, "", gflag.WithDefault(tc.value))
		p.Int64Opt(&bound, "bound-signed", "", 9, "", gflag.WithDefault(tc.value))
		assert.NoErr(t, p.Parse(nil))
		assert.Eq(t, tc.want, *v, "input %v", tc.value)
		assert.Eq(t, tc.want, bound, "input %v", tc.value)
	}
}

func TestUintBoundPointerDefaults(t *testing.T) {
	positive, negative := 42, -1
	for _, tc := range []struct {
		value *int
		want  uint
	}{{&positive, 42}, {&negative, ^uint(0)}, {nil, 0}} {
		p := gflag.New("pointer-default")
		var bound uint
		p.UintOpt(&bound, "unsigned", "", 9, "", gflag.WithDefault(tc.value))
		assert.NoErr(t, p.Parse(nil))
		assert.Eq(t, tc.want, bound)
	}
}
