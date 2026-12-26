package handlers

import (
	"errors"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type LPopCommand struct{}

type BLPopCommand struct{}

func (BLPopCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 2 {
		return nil, errors.New("BLPOP: command must have at least 2 arguments.")
	}

	key := args[0]
	timeout, err := strconv.ParseFloat(string(args[1]), 64)
	if err != nil {
		return nil, err
	}
	block := commands.Block{
		Args:    args[:len(args)-1],
		Context: ctx,
		Timeout: commands.GetTimeoutFromSeconds(timeout),
		Condition: func(ctx commands.CommandContext) bool {
			entry, found := ctx.Storage.Get(key)
			if found == false || entry.Type != storage.Array || len(entry.Items) == 0 {
				return false
			}
			return true
		},
		Exec: func(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
			entry, found := ctx.Storage.Get(key)
			if !found || len(entry.Items) == 0 {
				return resp.Array(nil), nil
			}
			popped := entry.Items[0]
			entry.Items = entry.Items[1:]
			ctx.Storage.Set(key, entry)
			return resp.Array([][]byte{key, popped}), nil
		}}
	ctx.BlockRegistry.CreateBlock(&block)
	return nil, nil
}

func (LPopCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 1 {
		return nil, errors.New("POP: command must have at least 1 argument.")
	}

	key := args[0]
	entry, found := ctx.Storage.Get(key)
	if found && entry.Type == storage.Array && len(entry.Items) > 0 {
		limit := getLimit(args)
		if limit > 1 {
			curr := entry.Items[0:limit]
			entry.Items = entry.Items[limit:]
			ctx.Storage.Set(key, entry)
			return resp.Array(curr), nil
		} else {
			curr := entry.Items[0]
			entry.Items = entry.Items[1:]
			ctx.Storage.Set(key, entry)
			return resp.BulkString(curr), nil
		}
	} else {
		return resp.NullBulkString(), nil
	}
}

func getLimit(args [][]byte) int {
	limit := 1
	if len(args) > 1 {
		limitArg, err := strconv.Atoi(string(args[1]))
		if err == nil && limitArg > 0 {
			limit = limitArg
		}
	}
	return limit
}
