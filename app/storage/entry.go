package storage

import (
	"errors"
	"strconv"
	"strings"
)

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

func (storage *Storage) ValidateEntryID(streamKey []byte, entryID string) error {
	timestamp, sequence, err := splitStreamEntryID(entryID)
	if err != nil {
		return err
	}
	if timestamp < 0 || sequence < 1 {
		return errors.New("The ID specified in XADD must be greater than 0-0")
	}
	entry, found := storage.Get(streamKey)
	if found && entry.Type == Stream && len(entry.StreamEntries) > 0 {
		lastStreamEntry := entry.StreamEntries[len(entry.StreamEntries)-1]
		lastTimestamp, lastSequence, _ := splitStreamEntryID(string(lastStreamEntry.ID))
		if lastTimestamp > timestamp || timestamp == lastTimestamp && lastSequence >= sequence {
			return errors.New("The ID specified in XADD is equal or smaller than the target stream top item")
		}
	}
	return nil
}

func splitStreamEntryID(entryID string) (int64, int64, error) {
	timestamp, sequence, found := strings.Cut(entryID, "-")
	if !found {
		return 0, 0, errors.New("Separator was not found")
	}
	timestampMs, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	sequenceNum, err := strconv.ParseInt(sequence, 10, 64)
	return timestampMs, sequenceNum, nil
}
