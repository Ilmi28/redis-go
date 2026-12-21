package commands

import (
	"bytes"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type EchoCommand struct{}

func (EchoCommand) Run(args [][]byte, ctx CommandContext) ([]byte, error) {
	out := resp.BulkString(bytes.Join(args, []byte("")))
	return out, nil
}
