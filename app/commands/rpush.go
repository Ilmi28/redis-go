package commands

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type RPushCommand struct{}

func (RPushCommand) Run(args [][]byte, ctx CommandContext) ([]byte, error) {
	if len(args) != 2 {
		return nil, errors.New("RPUSH command must have 2 arguments.")
	}
	key := args[0]
	value := args[1]
	existing, found := ctx.Storage.Get(key)
	if found && existing.Type == storage.Array {
		existing.Items = append(existing.Items, value)
		ctx.Storage.Set(key, existing)
		return resp.Integer(len(existing.Items)), nil
	} else {
		ctx.Storage.Set(key, storage.Entry{
			Type:  storage.Array,
			Items: append(existing.Items, value),
		})
		return resp.Integer(1), nil
	}
}
