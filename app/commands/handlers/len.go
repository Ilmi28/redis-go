package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type LLenCommand struct{}

func (LLenCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) != 1 {
		return nil, errors.New("LEN: command must have only 1 argument.")
	}
	key := args[0]
	existing, found := ctx.Storage.Get(key)
	if found && existing.Type == storage.Array {
		return resp.Integer(len(existing.Items)), nil
	} else {
		return resp.Integer(0), nil
	}
}
