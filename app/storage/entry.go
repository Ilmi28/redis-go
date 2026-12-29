package storage

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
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
	ID       []byte
	Time     int64
	Sequence int64
	Pairs    map[string][]byte
}

func (storage *Storage) ProcessEntryID(streamKey []byte, entryID string) (int64, int64, error) {
	if entryID == "*" {
		return time.Now().UnixMilli(), 0, nil
	}
	left, right, found := strings.Cut(entryID, "-")
	if !found {
		return 0, 0, errors.New("Separator was not found")
	}
	time, err := strconv.ParseInt(left, 10, 64)
	if err != nil {
		return 0, 0, err
	}
	lastTimeStreamEntry, lastTimeEntryFound := getLastTimeStreamEntry(storage, streamKey, time)
	var sequence int64
	if right == "*" {
		if lastTimeEntryFound {
			sequence = lastTimeStreamEntry.Sequence + 1
		} else if time == 0 {
			sequence = 1
		} else {
			sequence = 0
		}
	} else {
		seq, err := strconv.ParseInt(right, 10, 64)
		if err != nil {
			return 0, 0, err
		}
		sequence = seq
	}
	if time < 0 || sequence < 0 || (sequence < 1 && time == 0) {
		return 0, 0, errors.New("The ID specified in XADD must be greater than 0-0")
	}
	lastStreamEntry, lastEntryFound := getLastStreamEntry(storage, streamKey)
	if lastEntryFound {
		lastTimestamp, lastSequence := lastStreamEntry.Time, lastStreamEntry.Sequence
		if lastTimestamp > time || time == lastTimestamp && lastSequence >= sequence {
			return 0, 0, errors.New("The ID specified in XADD is equal or smaller than the target stream top item")
		}
	}
	return time, sequence, nil
}

func ConvertToEntryID(time int64, sequence int64) []byte {
	return []byte(fmt.Sprintf("%d-%d", time, sequence))
}

func getLastTimeStreamEntry(storage *Storage, streamKey []byte, time int64) (StreamEntry, bool) {
	entry, found := storage.Get(streamKey)
	if found && entry.Type == Stream && len(entry.StreamEntries) > 0 {
		for i := len(entry.StreamEntries) - 1; i >= 0; i-- {
			if entry.StreamEntries[i].Time == time {
				return entry.StreamEntries[i], true
			}
		}
		return StreamEntry{}, false
	}
	return StreamEntry{}, false
}

func getLastStreamEntry(storage *Storage, streamKey []byte) (StreamEntry, bool) {
	entry, found := storage.Get(streamKey)
	if found && entry.Type == Stream && len(entry.StreamEntries) > 0 {
		return entry.StreamEntries[len(entry.StreamEntries)-1], true
	}
	return StreamEntry{}, false
}
