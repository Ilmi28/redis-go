package handlers

import (
	"errors"
	"fmt"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type LRangeCommand struct{}

type XRangeCommand struct{}

func (XRangeCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 1 {
		return nil, errors.New("usage: XRANGE key from to")
	}
	key := args[0]
	entry, found := ctx.Storage.Get(key)
	if !found || entry.Type != storage.Stream {
		return resp.Array(nil), nil
	}
	fromTime, fromSeq, err := storage.GetTimeSequence(string(args[1]), entry, true)
	if err != nil {
		return nil, err
	}
	toTime, toSeq, err := storage.GetTimeSequence(string(args[2]), entry, false)
	if err != nil {
		return nil, err
	}
	var out []resp.RecursiveArrayElement
	for _, entry := range entry.StreamEntries {
		var entryArr []resp.RecursiveArrayElement
		if fromTime > entry.Time || (fromTime <= entry.Time && fromSeq > entry.Sequence) {
			continue
		}
		if toTime > -1 && entry.Time > toTime || (entry.Time <= toTime && entry.Sequence > toSeq) {
			break
		}
		var pairs [][]byte
		for _, pair := range entry.Pairs {
			pairs = append(pairs, pair.Key)
			pairs = append(pairs, pair.Value)
		}
		entryID := []byte(fmt.Sprintf("%d-%d", entry.Time, entry.Sequence))
		entryArr = append(entryArr, resp.RecursiveArrayElement{
			Type:  resp.RespText,
			Value: entryID,
		})
		entryArr = append(entryArr, resp.RecursiveArrayElement{
			Type:  resp.RespArray,
			Value: resp.Array(pairs),
		})
		out = append(out, resp.RecursiveArrayElement{
			Type:  resp.RespArray,
			Value: resp.RecursiveArray(entryArr),
		})
	}
	return resp.RecursiveArray(out), nil
}

func (LRangeCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 1 {
		return nil, errors.New("usage: LRANGE key")
	}
	key := args[0]
	existing, found := ctx.Storage.Get(key)
	if found {
		from, to := getFromTo(args, existing.Items)
		return handleFound(existing.Items, from, to)
	} else {
		return resp.Array([][]byte{}), nil
	}
}

func getFromTo(args [][]byte, items [][]byte) (int, int) {
	from, to := 0, len(items)
	if len(args) > 1 {
		fromArg, err := strconv.Atoi(string(args[1]))
		if err == nil {
			from = fromArg
		}
	}

	if len(args) > 2 {
		toArg, err := strconv.Atoi(string(args[2]))
		if err == nil {
			to = toArg
		}
	}

	return from, to
}

func handleFound(items [][]byte, from int, to int) ([]byte, error) {
	if from < 0 {
		from += len(items)
	}
	if to < 0 {
		to += len(items)
	}

	if from < 0 {
		from = 0
	}
	if to < 0 {
		to = 0
	}

	if to < from {
		return resp.Array([][]byte{}), nil
	}
	if to >= len(items) {
		return resp.Array(items[from:len(items)]), nil
	}
	return resp.Array(items[from : to+1]), nil
}
