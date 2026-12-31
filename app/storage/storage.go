package storage

import (
	"sync"
	"time"
)

type Storage struct {
	mu      sync.RWMutex
	entries map[string]Entry
}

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

func CreateNew() *Storage {
	entries := make(map[string]Entry)
	storage := Storage{
		entries: entries,
	}
	return &storage
}

func (storage *Storage) Get(key []byte) (Entry, bool) {
	storage.mu.RLock()
	defer storage.mu.RUnlock()
	entry, ok := storage.entries[string(key)]
	if entry.Expiry != 0 && entry.Expiry < time.Now().UnixMilli() {
		return Entry{}, false
	}
	return entry, ok
}

func (storage *Storage) Set(key []byte, entry Entry) {
	storage.mu.Lock()
	defer storage.mu.Unlock()
	storage.entries[string(key)] = entry
}
