package gflag_test

import (
	"strings"
	"testing"

	"github.com/gookit/gcli/v3/gflag"
	"github.com/gookit/goutil/x/assert"
)

// CliArg.Handler is the read handler of GetValue(): binding a value stores it as
// it is. Running the handler at bind time too applied it twice, so the second run
// got an already converted value and GetValue panicked (or wrapped the value again).
func TestArgument_HandlerRunsOnRead(t *testing.T) {
	arg := gflag.NewArgument("tags", "comma-separated tags")
	arg.Handler = func(value any) any {
		return strings.Split(value.(string), ",")
	}

	assert.NoErr(t, arg.SetValue("red,blue"))
	assert.Eq(t, "red,blue", arg.Val())
	assert.Eq(t, []string{"red", "blue"}, arg.GetValue())
	assert.Eq(t, []string{"red", "blue"}, arg.GetValue())

	// a handler set after binding works the same way
	arg2 := gflag.NewArgument("tags2", "comma-separated tags")
	assert.NoErr(t, arg2.SetValue("x,y"))
	arg2.Handler = func(value any) any {
		return strings.Split(value.(string), ",")
	}
	assert.Eq(t, []string{"x", "y"}, arg2.GetValue())
}
