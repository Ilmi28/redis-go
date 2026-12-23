package commands

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type RPushCommand struct{}

func (RPushCommand) Run(args [][]byte, ctx CommandContext) ([]byte, error) {
	if len(args) < 2 {
		return nil, errors.New("RPUSH: command must have at least 2 arguments.")
	}
	key := args[0]
	existing, found := ctx.Storage.Get(key)
	if found && existing.Type == storage.Array {
		appended, length := appendToExisting(args, existing.Items)
		existing.Items = appended
		ctx.Storage.Set(key, existing)
		return resp.Integer(length), nil
	} else {
		appended, length := appendToExisting(args, [][]byte{})
		ctx.Storage.Set(key, storage.Entry{
			Type:  storage.Array,
			Items: appended,
		})
		return resp.Integer(length), nil
	}
}

func appendToExisting(args [][]byte, items [][]byte) ([][]byte, int) {
	for i := 1; i < len(args); i++ {
		items = append(items, args[i])
	}
	return items, len(items)
}
