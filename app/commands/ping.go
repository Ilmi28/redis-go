package commands

import "github.com/codecrafters-io/redis-starter-go/app/resp"

type PingCommand struct{}

func (PingCommand) Run(args [][]byte) ([]byte, error) {
	out := resp.EncodeSimpleString([]byte("PONG"))
	return out, nil
}
