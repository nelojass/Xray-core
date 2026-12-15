package bytespool

import "sync"

func createAllocFunc(size int32) func() interface{} {
	return func() interface{} {
		return make([]byte, size)
	}
}

// Keep the upstream pool sizes and add an exact 4K class for memory-sensitive
// tunnel readers. Without it, NewWithSize(4096) rounds up to 8K.
var poolSize = [...]int32{2048, 4096, 8192, 32768, 131072}

var pool [len(poolSize)]sync.Pool

func init() {
	for i, size := range poolSize {
		pool[i] = sync.Pool{
			New: createAllocFunc(size),
		}
	}
}

// GetPool returns a sync.Pool that generates bytes array with at least the given size.
// It may return nil if no such pool exists.
//
// xray:api:stable
func GetPool(size int32) *sync.Pool {
	for idx, ps := range poolSize {
		if size <= ps {
			return &pool[idx]
		}
	}
	return nil
}

// Alloc returns a byte slice with at least the given size. Minimum size of returned slice is 2048.
//
// xray:api:stable
func Alloc(size int32) []byte {
	pool := GetPool(size)
	if pool != nil {
		return pool.Get().([]byte)
	}
	return make([]byte, size)
}

// Free puts a byte slice into the internal pool.
//
// xray:api:stable
func Free(b []byte) {
	size := int32(cap(b))
	b = b[0:cap(b)]
	for i, pooledSize := range poolSize {
		if size == pooledSize {
			pool[i].Put(b)
			return
		}
	}
}
