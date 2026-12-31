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
		return nil, errors.New("usage: XADD stream_key key1 value1 key2 value2 ...")
	}
	streamKey := args[0]
	time, sequence, err := ctx.Storage.ProcessEntryID(streamKey, string(args[1]))
	if err != nil {
		return nil, err
	}
	entry, found := ctx.Storage.Get(streamKey)
	if found && entry.Type == storage.Stream {
		entry.StreamEntries = append(entry.StreamEntries, getStreamEntry(args, time, sequence))
		ctx.Storage.Set(streamKey, entry)
	} else {
		entry := storage.Entry{
			Type:          storage.Stream,
			StreamEntries: []storage.StreamEntry{getStreamEntry(args, time, sequence)},
		}
		ctx.Storage.Set(streamKey, entry)
	}
	return resp.BulkString(storage.ConvertToEntryID(time, sequence)), nil
}

func getStreamEntry(args [][]byte, time int64, sequence int64) storage.StreamEntry {
	pairArgs := args[2:]
	pairs := make([]storage.Pair, 0, len(pairArgs)/2)
	for i := 0; i+1 < len(pairArgs); i += 2 {
		pairs = append(pairs, storage.Pair{
			Key:   pairArgs[i],
			Value: pairArgs[i+1],
		})
	}
	return storage.StreamEntry{
		Pairs:    pairs,
		Time:     time,
		Sequence: sequence,
	}
}
