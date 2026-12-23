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
	if to < from {
		return resp.Array([][]byte{}), nil
	}
	existing, found := ctx.Storage.Get(key)
	if found {
		if to > len(existing.Items) {
			return resp.Array(existing.Items[from:len(existing.Items)]), nil
		}
		return resp.Array(existing.Items[from : to+1]), nil
	} else {
		return resp.Array([][]byte{}), nil
	}
}
