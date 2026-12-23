package commands

import (
	"errors"
	"strconv"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type LPopCommand struct{}

func (LPopCommand) Run(args [][]byte, ctx CommandContext) ([]byte, error) {
	if len(args) < 1 {
		return nil, errors.New("POP: command must have at least 1 argument.")
	}

	key := args[0]
	existing, found := ctx.Storage.Get(key)
	if found && existing.Type == storage.Array && len(existing.Items) > 0 {
		limit := getLimit(args)
		if limit > 1 {
			curr := existing.Items[0:limit]
			existing.Items = existing.Items[limit:]
			ctx.Storage.Set(key, existing)
			return resp.Array(curr), nil
		} else {
			curr := existing.Items[0]
			existing.Items = existing.Items[1:]
			ctx.Storage.Set(key, existing)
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
