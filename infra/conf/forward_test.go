package conf_test

import (
	"testing"

	"github.com/xtls/xray-core/common/serial"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/infra/conf"
	"google.golang.org/protobuf/proto"
)

func TestForwardConfiguration(t *testing.T) {
	rule, err := conf.ParseRule([]byte(`{"type":"field","network":"tcp","outboundTag":"out","ruleTag":"selected"}`))
	if err != nil || rule.GetRuleTag() != "selected" || rule.GetTag() != "out" {
		t.Fatalf("unexpected route %v, err %v", rule, err)
	}
	if _, err := conf.OutboundConfigLoader.LoadWithID([]byte("{}"), "freedom"); err != nil {
		t.Fatal(err)
	}
	want := serial.ToTypedMessage(rule)
	cfg := &core.OutboundHandlerConfig{ForwardSettings: want}
	field := cfg.ProtoReflect().Descriptor().Fields().ByName("forward_settings")
	if field == nil || field.Number() != 6 {
		t.Fatal("forward_settings must keep wire number 6")
	}
	b, err := proto.Marshal(cfg)
	if err != nil {
		t.Fatal(err)
	}
	var got core.OutboundHandlerConfig
	if err := proto.Unmarshal(b, &got); err != nil || !proto.Equal(got.GetForwardSettings(), want) {
		t.Fatalf("could not round-trip forward_settings, got %v, err %v", &got, err)
	}
}
