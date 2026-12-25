package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type GetCommand struct{}

func (GetCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) != 1 {
		return nil, errors.New("GET: command must contain 1 argument.")
	}
	entry, found := ctx.Storage.Get(args[0])
	if !found {
		return resp.NullBulkString(), nil
	}
	return resp.BulkString(entry.Value), nil
}
