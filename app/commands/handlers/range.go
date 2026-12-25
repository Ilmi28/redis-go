package handlers

import (
	"errors"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type LRangeCommand struct{}

func (LRangeCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 1 {
		return nil, errors.New("LRANGE: command requires at least 1 argument.")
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
