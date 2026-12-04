package channel_test

import (
	"testing"

	"github.com/vibroaxe/yk-touch-notifier-windows/internal/channel"
	"github.com/vibroaxe/yk-touch-notifier-windows/internal/session"
)

func TestMessagesOnTheWire(t *testing.T) {
	cases := []struct {
		msg  channel.Message
		wire string
	}{
		{channel.Message{Started: true, Kind: session.Sign}, "started sign\n"},
		{channel.Message{Started: true, Kind: session.Authenticate}, "started authenticate\n"},
		{channel.Message{Started: true, Kind: session.Decrypt}, "started decrypt\n"},
		{channel.Message{Started: false}, "ended\n"},
	}
	for _, c := range cases {
		t.Run(c.wire, func(t *testing.T) {
			if got := string(channel.Encode(c.msg)); got != c.wire {
				t.Fatalf("Encode = %q, want %q", got, c.wire)
			}
			got, ok := channel.Decode(c.wire[:len(c.wire)-1])
			if !ok || got != c.msg {
				t.Fatalf("Decode(%q) = %+v, %v; want %+v", c.wire, got, ok, c.msg)
			}
		})
	}
}

func TestEndedCarriesNoKind(t *testing.T) {
	if got := string(channel.Encode(channel.Message{Started: false, Kind: session.Sign})); got != "ended\n" {
		t.Fatalf("got %q, want only \"ended\"", got)
	}
}

func TestDecodeRejectsAnythingElse(t *testing.T) {
	for _, line := range []string{"", "started", "started fly", "ended sign", "STARTED SIGN", "started sign extra", "hello"} {
		if m, ok := channel.Decode(line); ok {
			t.Errorf("Decode(%q) accepted as %+v", line, m)
		}
	}
}

func TestPipeNameIsPerUser(t *testing.T) {
	a := channel.PipeName("S-1-5-21-1-2-3-1001")
	b := channel.PipeName("S-1-5-21-1-2-3-1002")
	if a == b {
		t.Fatalf("two users share pipe %q", a)
	}
	if want := `\\.\pipe\yk-touch-notifier-windows-S-1-5-21-1-2-3-1001`; a != want {
		t.Fatalf("got %q, want %q", a, want)
	}
}
