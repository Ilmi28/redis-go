package resp

import (
	"fmt"

	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type EntryBounds struct {
	FromExclusive bool
	FromTime      int64
	ToTime        int64
	FromSeq       int64
	ToSeq         int64
}

func StreamEntry(entry storage.Entry, bounds EntryBounds) []byte {
	var out [][]byte
	for _, entry := range entry.StreamEntries {
		var entryArr [][]byte
		if !isInBounds(entry, bounds) {
			continue
		}
		var pairs [][]byte
		for _, pair := range entry.Pairs {
			pairs = append(pairs, pair.Key)
			pairs = append(pairs, pair.Value)
		}
		entryID := []byte(fmt.Sprintf("%d-%d", entry.Time, entry.Sequence))
		entryArr = append(entryArr, BulkString(entryID))
		entryArr = append(entryArr, Array(pairs))
		out = append(out, Array(entryArr))
	}
	return Array(out)
}

func isInBounds(entry storage.StreamEntry, bounds EntryBounds) bool {
	if bounds.FromExclusive {
		if entry.Time < bounds.FromTime || (entry.Time == bounds.FromTime && entry.Sequence <= bounds.FromSeq) {
			return false
		}
	} else {
		if entry.Time < bounds.FromTime || (entry.Time == bounds.FromTime && entry.Sequence < bounds.FromSeq) {
			return false
		}
	}

	if bounds.ToTime > -1 {
		if entry.Time > bounds.ToTime || (entry.Time == bounds.ToTime && entry.Sequence > bounds.ToSeq) {
			return false
		}
	}
	return true
}
