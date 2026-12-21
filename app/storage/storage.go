package storage

type Entry struct {
	Value []byte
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
	return entry, ok
}

func (storage *Storage) Set(key []byte, value []byte) {
	storage.entries[string(key)] = Entry{
		Value: value,
	}
}
