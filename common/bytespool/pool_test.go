package bytespool

import "testing"

func TestAllocHasExactFourKiBPool(t *testing.T) {
	b := Alloc(4096)
	if got, want := len(b), 4096; got != want {
		t.Fatalf("Alloc(4096) len = %d, want %d", got, want)
	}
	if got, want := cap(b), 4096; got != want {
		t.Fatalf("Alloc(4096) cap = %d, want %d", got, want)
	}
	Free(b)
}
