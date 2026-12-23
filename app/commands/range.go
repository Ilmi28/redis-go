package commands

import (
	"errors"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type LRangeCommand struct{}

func (LRangeCommand) Run(args [][]byte, ctx CommandContext) ([]byte, error) {
	if len(args) < 3 {
		return nil, errors.New("LRANGE: command requires at least three arguments.")
	}
	key := args[0]
	from, err := strconv.Atoi(string(args[1]))
	if err != nil {
		return nil, errors.New("LRANGE: first argument must be integer.")
	}
	to, err := strconv.Atoi(string(args[2]))
	if err != nil {
		return nil, errors.New("LRANGE: second argument must be integer.")
	}
	existing, found := ctx.Storage.Get(key)
	if found {
		return handleFound(existing.Items, from, to)
	} else {
		return resp.Array([][]byte{}), nil
	}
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
