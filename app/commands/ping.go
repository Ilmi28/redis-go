package commands

import "github.com/codecrafters-io/redis-starter-go/app/resp"

type PingCommand struct{}

func (PingCommand) Run(args [][]byte, ctx CommandContext) ([]byte, error) {
	out := resp.SimpleString([]byte("PONG"))
	return out, nil
}
