package router_test

import (
	"path/filepath"
	"testing"

	"github.com/xtls/xray-core/app/router"
	"github.com/xtls/xray-core/common/geodata"
)

func TestIOSDomainMatcher(t *testing.T) {
	rules, err := geodata.ParseDomainRules([]string{"domain:example.org", "full:exact.test", "keyword:part", "regexp:^rx[0-9]+$"}, geodata.Domain_Substr)
	if err != nil {
		t.Fatal(err)
	}
	rr := &router.RoutingRule{Domain: rules}
	m, err := router.NewMphMatcherGroupWithRouting(rr)
	if err != nil {
		t.Fatal(err)
	}
	if rr.Domain != nil {
		t.Fatal("inline rules retained after build")
	}
	for _, name := range []string{"mail.EXAMPLE.org", "exact.test", "apart.net", "rx42"} {
		if !m.ApplyDomain(name) {
			t.Errorf("did not match %q", name)
		}
	}
	if m.ApplyDomain("sub.exact.test") {
		t.Error("full match also matched a subdomain")
	}
}

func TestIOSGeoSiteRules(t *testing.T) {
	t.Setenv("xray.location.asset", filepath.Join("..", "..", "resources"))
	rules, err := geodata.ParseDomainRules([]string{"geosite:cn", "full:example.test"}, geodata.Domain_Substr)
	if err != nil {
		t.Fatal(err)
	}
	m, err := router.NewMphMatcherGroupWithRouting(&router.RoutingRule{Domain: rules})
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := m.DomainMatcher.(*geodata.DynamicDomainMatcher); !ok {
		t.Error("GeoSite rules must support registry reloads")
	}
	if !m.ApplyDomain("163.com") || !m.ApplyDomain("example.test") {
		t.Error("expected both GeoSite and inline rules to match")
	}
}
