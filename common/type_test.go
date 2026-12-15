package common_test

import (
	"context"
	"testing"

	. "github.com/xtls/xray-core/common"
)

type TConfig struct {
	value int
}

type YConfig struct {
	value string
}

func TestObjectCreation(t *testing.T) {
	f := func(ctx context.Context, t interface{}) (interface{}, error) {
		return func() int {
			return t.(*TConfig).value
		}, nil
	}

	Must(RegisterConfig((*TConfig)(nil), f))
	err := RegisterConfig((*TConfig)(nil), f)
	if err == nil {
		t.Error("expect non-nil error, but got nil")
	}

	g, err := CreateObject(context.Background(), &TConfig{value: 2})
	Must(err)
	if v := g.(func() int)(); v != 2 {
		t.Error("expect return value 2, but got ", v)
	}

	_, err = CreateObject(context.Background(), &YConfig{value: "T"})
	if err == nil {
		t.Error("expect non-nil error, but got nil")
	}
}

func TestDefaultConfigPrecedence(t *testing.T) {
	type config struct{}
	ctx := context.Background()
	cfg := new(config)
	fallback := func(context.Context, any) (any, error) { return "default", nil }
	explicit := func(context.Context, any) (any, error) { return "explicit", nil }

	Must(RegisterDefaultConfig(cfg, fallback))
	if got, err := CreateObject(ctx, cfg); err != nil || got != "default" {
		t.Fatalf("default creator returned %v, %v", got, err)
	}
	Must(RegisterConfig(cfg, explicit))
	if got, err := CreateObject(ctx, cfg); err != nil || got != "explicit" {
		t.Fatalf("explicit creator returned %v, %v", got, err)
	}
	if RegisterConfig(cfg, explicit) == nil {
		t.Fatal("duplicate explicit registration succeeded")
	}
}
