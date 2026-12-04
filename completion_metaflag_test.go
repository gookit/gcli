package gcli

import (
	"testing"

	"github.com/gookit/goutil/x/assert"
)

// hasMetaFlag decides whether a run enters completion mode (and then skips the app
// init hooks and option parsing). The end-of-options marker "--" makes every later
// token an operand, so a token that only looks like a completion request must not
// switch an ordinary command into completion mode.
func TestHasMetaFlag_stopsAtTerminator(t *testing.T) {
	// real completion requests keep working
	assert.True(t, hasMetaFlag([]string{"--in-completion", "build", ""}))
	assert.True(t, hasMetaFlag([]string{"--gen-completion", "bash"}))
	assert.True(t, hasMetaFlag([]string{"--gen-completion=bash"}))
	assert.True(t, hasMetaFlag([]string{"build", "--in-completion"}))

	// after "--" the tokens are command arguments
	assert.False(t, hasMetaFlag([]string{"echo", "--", "--gen-completion=bash"}))
	assert.False(t, hasMetaFlag([]string{"--", "--in-completion"}))
	assert.False(t, hasMetaFlag([]string{"echo", "--", "--in-completion", ""}))

	// a real meta flag before the marker still counts
	assert.True(t, hasMetaFlag([]string{"--in-completion", "--", "--gen-completion=bash"}))
}
