package jetsream

import (
	"context"
	"log/slog"
	"math/rand"
	"net/url"
	"testing"
	"time"

	_ "anhgelus.world/xrpc/internal"
	_ "pgregory.net/rapid"
)

var jetstream = []string{
	"wss://jetstream.us-east.bsky.network/subscribe",
	"wss://jetstream2.fr.hose.cam/subscribe",
	"wss://jetstream.fire.hose.cam/subscribe",
}

func genBase(ctx context.Context, t *testing.T) (*Feed, error) {
	v := jetstream[rand.Intn(len(jetstream))]
	t.Logf("using %s", v)
	u, err := url.Parse(v)
	if err != nil {
		return nil, err
	}
	f, err := New(slog.Default(), u, nil)
	if err != nil {
		return nil, err
	}
	return f, f.Connect(ctx, nil)
}

func TestFeed_Connect(t *testing.T) {
	if testing.Short() {
		t.Skip("not doing requests in short mode")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	f, err := genBase(ctx, t)
	if err != nil {
		t.Fatal(err)
	}
	defer cancel()
	var lastCursor uint64
	data := make(map[string]uint, 3)
	i := 0
	for e := range f.Listen() {
		i++
		lastCursor = e.Cursor
		data[string(e.Kind)]++
		if i%500 == 0 {
			t.Logf(
				"logs got %s=%d %s=%d %s=%d",
				CommitKind, data[string(CommitKind)],
				AccountKind, data[string(AccountKind)],
				IdentityKind, data[string(IdentityKind)],
			)
		}
	}
	if f.Connected() {
		t.Error("connected after listening closed")
	}
	if lastCursor != *f.Cursor {
		t.Errorf("invalid cursor: %d, wanted %d", *f.Cursor, lastCursor)
	}
}

func TestFeed_Reconnect(t *testing.T) {
	if testing.Short() {
		t.Skip("not doing requests in short mode")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	f, err := genBase(ctx, t)
	if err != nil {
		t.Fatal(err)
	}
	i := 0
	for i < 5000 {
		<-f.Listen()
		i++
		if i%(1000+rand.Intn(300)) == 0 {
			err = f.Reconnect(ctx)
			if err != nil {
				t.Fatal(err)
			}
		}
	}
}
