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
	if len(args) < 3 || !bytes.Equal(bytes.ToUpper(args[0]), []byte("STREAMS")) {
		return nil, errors.New("usage: XREAD STREAMS <key> <id>")
	}
	key := args[1]
	entry, found := ctx.Storage.Get(key)
	if !found || entry.Type != storage.Stream {
		return resp.Array(nil), nil
	}
	fromTime, fromSeq, err := storage.GetTimeSequence(string(args[2]), entry, true)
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
	keys_arr := resp.Array([][]byte{key, arr})
	return resp.Array([][]byte{keys_arr}), nil
}
