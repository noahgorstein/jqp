package help

import "testing"

func TestWrapLabelFollowsToggle(t *testing.T) {
	b := Bubble{keys: keys}
	if got := b.keys.wrap.Help().Desc; got != "unwrap lines" {
		t.Fatalf("wrapped: got %q", got)
	}
	b.SetWrap(false)
	if got := b.keys.wrap.Help().Desc; got != "wrap lines" {
		t.Fatalf("unwrapped: got %q", got)
	}
	b.SetWrap(true)
	if got := b.keys.wrap.Help().Desc; got != "unwrap lines" {
		t.Fatalf("wrapped again: got %q", got)
	}
	if keys.wrap.Help().Desc != "unwrap lines" {
		t.Fatal("SetWrap changed the shared default keys")
	}
}
