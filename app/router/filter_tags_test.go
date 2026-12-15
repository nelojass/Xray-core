package router_test

import (
	"context"
	"testing"

	"github.com/xtls/xray-core/app/router"
	"github.com/xtls/xray-core/common"
	"github.com/xtls/xray-core/common/net"
	"github.com/xtls/xray-core/common/session"
	routing_session "github.com/xtls/xray-core/features/routing/session"
)

func TestFilterRuleTags(t *testing.T) {
	r := new(router.Router)
	config := &router.Config{}
	for _, tag := range []string{"first", "second"} {
		config.Rule = append(config.Rule, &router.RoutingRule{
			RuleTag:   tag,
			TargetTag: &router.RoutingRule_Tag{Tag: tag + "-out"},
			Networks:  []net.Network{net.Network_TCP},
		})
	}
	if err := r.Init(context.Background(), config, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	ctx := session.ContextWithOutbounds(context.Background(), []*session.Outbound{{
		Target: net.TCPDestination(net.DomainAddress("example.com"), 80),
	}})
	for _, tc := range []struct {
		name string
		tags []string
		want string
	}{
		{"unfiltered", nil, "first-out"},
		{"skip first rule", []string{"second"}, "second-out"},
		{"duplicate tags", []string{"second", "second"}, "second-out"},
		{"preserve rule order", []string{"second", "first"}, "first-out"},
		{"no unfiltered retry", []string{"missing"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			route, err := r.PickRoute(routing_session.AsRoutingContextWithTags(ctx, tc.tags))
			if tc.want == "" {
				if err != common.ErrNoClue || route != nil {
					t.Fatalf("excluded rules must not match, got route %v, err %v", route, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if got := route.GetOutboundTag(); got != tc.want {
				t.Fatalf("got %q, want %q", got, tc.want)
			}
		})
	}
}
