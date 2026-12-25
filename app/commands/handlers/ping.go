package handlers

import (
	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type PingCommand struct{}

func (PingCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	out := resp.SimpleString([]byte("PONG"))
	return out, nil
}
