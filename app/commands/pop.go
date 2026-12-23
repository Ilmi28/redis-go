package commands

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type LPopCommand struct{}

func (LPopCommand) Run(args [][]byte, ctx CommandContext) ([]byte, error) {
	if len(args) != 1 {
		return nil, errors.New("POP: command must have only 1 argument.")
	}
	key := args[0]
	existing, found := ctx.Storage.Get(key)
	if found && existing.Type == storage.Array && len(existing.Items) > 0 {
		curr := existing.Items[0]
		existing.Items = existing.Items[1:]
		ctx.Storage.Set(key, existing)
		return resp.BulkString(curr), nil
	} else {
		return resp.NullBulkString(), nil
	}
}
