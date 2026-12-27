package storage

type EntryType int

const (
	Text EntryType = iota
	Array
	Stream
)

type Entry struct {
	Type          EntryType
	Value         []byte
	Items         [][]byte
	StreamEntries []StreamEntry
	Expiry        int64
}

type StreamEntry struct {
	ID    []byte
	Pairs map[string][]byte
}
