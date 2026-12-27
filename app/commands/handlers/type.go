package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type TypeCommand struct{}

func (TypeCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 1 {
		return nil, errors.New("usage TYPE some_key")
	}
	entry, found := ctx.Storage.Get(args[0])
	if !found {
		return resp.SimpleString([]byte("none")), nil
	}
	var entryType string
	if entry.Type == storage.Text {
		entryType = "string"
	} else if entry.Type == storage.Stream {
		entryType = "stream"
	} else if entry.Type == storage.Array {
		entryType = "list"
	}
	return resp.SimpleString([]byte(entryType)), nil
}
