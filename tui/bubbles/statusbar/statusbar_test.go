package statusbar

import (
	"strings"
	"testing"
	"time"

	"github.com/noahgorstein/jqp/tui/theme"
)

func TestOnlyLatestMessageTimesOut(t *testing.T) {
	b := New(theme.Theme{})
	b.StatusMessageLifetime = time.Millisecond
	first := b.NewStatusMessage("first", true)
	second := b.NewStatusMessage("second", true)
	b, _ = b.Update(first())
	if !strings.Contains(b.View(), "second") {
		t.Fatal("an older message's timeout hid the newer message")
	}
	b, _ = b.Update(second())
	if strings.Contains(b.View(), "second") {
		t.Fatal("want the message hidden after its own timeout")
	}
}
