package dispatcher_test

import (
	"context"
	"testing"

	"github.com/xtls/xray-core/app/dispatcher"
	"github.com/xtls/xray-core/app/stats"
	"github.com/xtls/xray-core/common/buf"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/common/session"
	"github.com/xtls/xray-core/features/policy"
	"github.com/xtls/xray-core/transport"
)

type clientPolicy struct{ policy.Manager }

func (clientPolicy) ForLevel(uint32) policy.Session {
	return policy.Session{Stats: policy.Stats{UserUplink: true, UserDownlink: true}}
}

func TestUplinkClientID(t *testing.T) {
	ctx := session.ContextWithInbound(context.Background(), &session.Inbound{
		User: &protocol.MemoryUser{Email: "user@example.org"},
	})
	for id, name := range map[uint64]string{0: "user@example.org", 42: "42"} {
		manager, err := stats.NewManager(ctx, &stats.Config{})
		if err != nil {
			t.Fatal(err)
		}
		link := dispatcher.WrapLink(session.ClientIdWithContext(ctx, id), clientPolicy{}, manager, &transport.Link{})
		want := manager.GetCounter("user>>>" + name + ">>>traffic>>>uplink")
		if want == nil || link.Reader.(*buf.TimeoutWrapperReader).Counter != want {
			t.Fatalf("unexpected uplink counter for client %d", id)
		}
	}
}

func TestDownlinkClientID(t *testing.T) {
	manager, err := stats.NewManager(context.Background(), &stats.Config{})
	if err != nil {
		t.Fatal(err)
	}
	for _, override := range []bool{false, true} {
		stat := &dispatcher.SizeStatWriter{Writer: buf.Discard}
		var writer buf.Writer = stat
		if override {
			writer = &buf.EndpointOverrideWriter{Writer: writer}
		}
		dispatcher.SetClientDownlinkCounter(writer, manager, 42)
		want := manager.GetCounter("user>>>42>>>traffic>>>downlink")
		if want == nil || stat.Counter != want {
			t.Fatalf("unexpected downlink counter with endpoint override %v", override)
		}
	}
}
