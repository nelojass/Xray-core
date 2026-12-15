package router

import (
	"runtime/debug"

	"github.com/xtls/xray-core/common/errors"
	"github.com/xtls/xray-core/common/geodata"
	"github.com/xtls/xray-core/common/strmatcher"
)

// NewMphMatcherGroupWithRouting frees inline rules before building the iOS hash table.
// GeoSite references stay in the registry so that file reloads still reach the router.
func NewMphMatcherGroupWithRouting(rr *RoutingRule) (*DomainMatcher, error) {
	if len(rr.Domain) == 0 {
		return nil, errors.New("no domains")
	}
	for _, rule := range rr.Domain {
		if rule.GetGeosite() != nil {
			return NewDomainMatcher(rr.Domain)
		}
	}

	group := strmatcher.NewMphMatcherGroup()
	for _, rule := range rr.Domain {
		d := rule.GetCustom()
		if d == nil {
			return nil, errors.New("missing domain rule")
		}
		var kind strmatcher.Type
		switch d.Type {
		case geodata.Domain_Substr:
			kind = strmatcher.Substr
		case geodata.Domain_Regex:
			kind = strmatcher.Regex
		case geodata.Domain_Domain:
			kind = strmatcher.Domain
		case geodata.Domain_Full:
			kind = strmatcher.Full
		default:
			return nil, errors.New("unsupported domain type ", d.Type)
		}
		if _, err := group.AddPattern(d.Value, kind); err != nil {
			return nil, err
		}
	}
	rr.Domain = nil
	debug.FreeOSMemory()
	group.BuildForIOS()
	return &DomainMatcher{DomainMatcher: group}, nil
}
