package gflag_test

import (
	"fmt"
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
	}{{" 42 ", 42}, {"010", 10}, {"+42", 42}, {"1.6", 2}, {"-1", ^uint64(0)}} {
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
