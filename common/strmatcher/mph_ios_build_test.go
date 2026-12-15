package strmatcher

import (
	"fmt"
	"testing"
)

func TestBuildForIOSBuckets(t *testing.T) {
	g := NewMphMatcherGroup()
	for i := range 257 {
		if _, err := g.AddPattern(fmt.Sprintf("host%d.example", i), Domain); err != nil {
			t.Fatal(err)
		}
	}
	g.BuildForIOS()
	for i := range 257 {
		if len(g.Match(fmt.Sprintf("www.host%d.example", i))) == 0 {
			t.Fatalf("missing domain in bucket for host%d", i)
		}
	}
	if len(g.Match("www.other.example")) != 0 {
		t.Fatal("matched an unrelated domain")
	}
}
