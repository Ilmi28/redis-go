package handlers

import (
	"bytes"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type EchoCommand struct{}

func (EchoCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	out := resp.BulkString(bytes.Join(args, []byte("")))
	return out, nil
}
