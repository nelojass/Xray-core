package common

import (
	"context"
	"reflect"
	"sync"

	"github.com/xtls/xray-core/common/errors"
)

// ConfigCreator is a function to create an object by a config.
type ConfigCreator func(ctx context.Context, config interface{}) (interface{}, error)

var (
	typeCreatorRegistry sync.Map // reflect.Type -> ConfigCreator
	defaultCreators     sync.Map // reflect.Type -> ConfigCreator
)

// RegisterConfig registers a global config creator. The config can be nil but must have a type.
func RegisterConfig(config interface{}, configCreator ConfigCreator) error {
	configType := reflect.TypeOf(config)
	if _, found := typeCreatorRegistry.LoadOrStore(configType, configCreator); found {
		return errors.New(configType.Name() + " is already registered")
	}
	return nil
}

// RegisterDefaultConfig provides a fallback without taking the registration slot
// used by an embedding application. Explicit registrations always take precedence.
func RegisterDefaultConfig(config interface{}, creator ConfigCreator) error {
	t := reflect.TypeOf(config)
	if _, found := defaultCreators.LoadOrStore(t, creator); found {
		return errors.New(t.String() + " already has a default creator")
	}
	return nil
}

// CreateObject creates an object using the registered creator or its default.
func CreateObject(ctx context.Context, config interface{}) (interface{}, error) {
	configType := reflect.TypeOf(config)
	creator, found := typeCreatorRegistry.Load(configType)
	if !found {
		creator, found = defaultCreators.Load(configType)
	}
	if !found {
		return nil, errors.New(configType.String() + " is not registered")
	}
	return creator.(ConfigCreator)(ctx, config)
}
