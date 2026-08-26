package dedup

import "github.com/cespare/xxhash/v2"

func Key(parts ...string) uint64 {
	hasher := xxhash.New()
	for _, part := range parts {
		hasher.WriteString(part)
		hasher.Write([]byte{0})
	}
	return hasher.Sum64()
}
