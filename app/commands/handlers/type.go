package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type TypeCommand struct{}

func (TypeCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 1 {
		return nil, errors.New("usage TYPE some_key")
	}
	_, found := ctx.Storage.Get(args[0])
	if !found {
		return resp.SimpleString([]byte("none")), nil
	}
	return resp.SimpleString([]byte("string")), nil
}
