package session_test

import (
	"context"
	"testing"

	"github.com/xtls/xray-core/common/session"
)

func TestClientIDAndStreamSettings(t *testing.T) {
	ctx := session.ClientIdWithContext(context.Background(), 42)
	ctx = session.ContextWithStreamSettings(ctx, "stream")
	if session.ClientIdFromContext(ctx) != 42 {
		t.Fatal("stream settings overwrote the client ID")
	}
	ctx = session.ClientIdWithContext(ctx, 123)
	if session.StreamSettingsFromContext(ctx) != "stream" {
		t.Fatal("client ID overwrote the stream settings")
	}
}
