package storage

import "time"

type EntryType int

const (
	Text EntryType = iota
	Array
)

type Entry struct {
	Type   EntryType
	Value  []byte
	Items  [][]byte
	Expiry int64
}

type Storage struct {
	entries map[string]Entry
}

func CreateNew() *Storage {
	entries := make(map[string]Entry)
	storage := Storage{
		entries: entries,
	}
	return &storage
}

func (storage *Storage) Get(key []byte) (Entry, bool) {
	entry, ok := storage.entries[string(key)]
	if entry.Expiry != 0 && entry.Expiry < time.Now().UnixMilli() {
		return Entry{}, false
	}
	return entry, ok
}

func (storage *Storage) Set(key []byte, entry Entry) {
	storage.entries[string(key)] = entry
}
