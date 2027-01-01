package handlers

import (
	"bytes"
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type XReadCommand struct{}

func (XReadCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 3 || !bytes.Equal(bytes.ToUpper(args[0]), []byte("STREAMS")) || len(args)%2 == 0 {
		return nil, errors.New("usage: XREAD STREAMS <key> <id>")
	}
	streamBoundary := (len(args) / 2) + 1
	keys := args[1:streamBoundary]
	ids := args[streamBoundary:]
	out := [][]byte{}
	for i := 0; i < len(keys); i++ {
		key := keys[i]
		entry, found := ctx.Storage.Get(key)
		if !found || entry.Type != storage.Stream {
			out = append(out, resp.Array(nil))
			continue
		}
		fromTime, fromSeq, err := storage.GetTimeSequence(string(ids[i]), entry, true)
		if err != nil {
			return nil, err
		}
		bounds := resp.EntryBounds{
			FromTime: fromTime,
			FromSeq:  fromSeq,
			ToTime:   -1,
			ToSeq:    -1,
		}
		arr := resp.StreamEntry(entry, bounds)
		out = append(out, resp.Array([][]byte{key, arr}))
	}
	return resp.Array(out), nil
}
