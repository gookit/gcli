package gflag_test

import (
	"testing"

	"github.com/gookit/gcli/v3/gflag"
)

func TestInheritOptsFromSkipsNameMatchingLocalShort(t *testing.T) {
	parent := gflag.New("parent")
	var inherited, other string
	parent.StrOpt2(&inherited, "n", "parent n", gflag.WithRequired())
	parent.StrOpt(&other, "other", "", "", "unrelated")

	child := gflag.New("child")
	var local string
	child.StrOpt(&local, "name", "n", "", "local name")
	child.InheritOptsFrom(parent)

	if child.HasOption("n") {
		t.Error("inherited option shadows the local short-name namespace")
	}
	if err := child.Parse([]string{"-n", "local", "--other", "shared"}); err != nil {
		t.Fatal(err)
	}
	if local != "local" || inherited != "" || other != "shared" {
		t.Errorf("local=%q inherited=%q other=%q", local, inherited, other)
	}
}
