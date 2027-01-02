package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type XReadCommand struct{}

func (XReadCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if bytes.Equal(bytes.ToUpper(args[0]), []byte("STREAMS")) {
		if len(args) < 3 || len(args)%2 == 0 {
			return nil, errors.New("usage: XREAD STREAMS <key> <id>")
		}
		return handleRead(args, ctx)
	} else if bytes.Equal(bytes.ToUpper(args[0]), []byte("BLOCK")) {
		if len(args) < 5 || !bytes.Equal(bytes.ToUpper(args[2]), []byte("STREAMS")) {
			return nil, errors.New("usage: XREAD BLOCK <milliseconds> STREAMS <key> <id>")
		}
		key := args[3]
		id := args[4]
		entry, found := ctx.Storage.Get(key)
		if bytes.Equal(id, []byte("$")) {
			if !found || entry.Type != storage.Stream || len(entry.StreamEntries) == 0 {
				id = []byte("0-1")
			} else {
				lastEntry := entry.StreamEntries[len(entry.StreamEntries)-1]
				id = []byte(fmt.Sprintf("%d-%d", lastEntry.Time, lastEntry.Sequence))
			}
		}
		ms, err := strconv.ParseInt(string(args[1]), 10, 64)
		var timeout int64
		if ms == 0 {
			timeout = 0
		} else {
			timeout = time.Now().UnixMilli() + ms
		}
		if err != nil {
			return nil, errors.New("usage: XREAD BLOCK <milliseconds> STREAMS <key> <id>")
		}
		block := commands.Block{
			Args:    [][]byte{[]byte("STREAMS"), key, id},
			Context: ctx,
			Timeout: timeout,
			Condition: func(ctx commands.CommandContext) bool {
				entry, found := ctx.Storage.Get(key)
				if !found || entry.Type != storage.Stream || len(entry.StreamEntries) == 0 {
					return false
				}
				fromTime, fromSeq, _ := storage.GetTimeSequence(string(id), entry, true)
				lastEntry := entry.StreamEntries[len(entry.StreamEntries)-1]
				if lastEntry.Time > fromTime || (lastEntry.Time == fromTime && lastEntry.Sequence > fromSeq) {
					return true
				}
				return false
			},
			Exec: func(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
				return handleRead(args, ctx)
			},
		}
		ctx.BlockRegistry.CreateBlock(&block)
		return nil, nil
	}
	return nil, errors.New("usage: XREAD STREAMS <key> <id>")
}

func handleRead(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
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
			FromExclusive: true,
			FromTime:      fromTime,
			FromSeq:       fromSeq,
			ToTime:        -1,
			ToSeq:         -1,
		}
		arr := resp.StreamEntry(entry, bounds)
		out = append(out, resp.Array([][]byte{key, arr}))
	}
	return resp.Array(out), nil
}
