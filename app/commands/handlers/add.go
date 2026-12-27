package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type XAddCommand struct{}

func (XAddCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 4 || len(args)%2 != 0 {
		return nil, errors.New("usage: XADD stream_key key1 value1 key2 value2...")
	}
	streamKey := args[0]
	entryID := args[1]
	err := ctx.Storage.ValidateEntryID(streamKey, string(entryID))
	if err != nil {
		return nil, err
	}
	entry, found := ctx.Storage.Get(streamKey)
	if found && entry.Type == storage.Stream {
		entry.StreamEntries = append(entry.StreamEntries, getStreamEntry(args))
		ctx.Storage.Set(streamKey, entry)
	} else {
		entry := storage.Entry{
			Type:          storage.Stream,
			StreamEntries: []storage.StreamEntry{getStreamEntry(args)},
		}
		ctx.Storage.Set(streamKey, entry)
	}
	return resp.BulkString(entryID), nil
}

func getStreamEntry(args [][]byte) storage.StreamEntry {
	pairCount := (len(args) / 2) - 1
	pairs := make(map[string][]byte)
	for i := 2; i < pairCount; i += 2 {
		pairs[string(args[i])] = args[i+1]
	}
	streamEntry := storage.StreamEntry{
		ID:    args[1],
		Pairs: pairs,
	}
	return streamEntry
}
