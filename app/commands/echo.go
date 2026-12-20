package commands

import (
	"bytes"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type EchoCommand struct{}

func (EchoCommand) Run(args [][]byte) ([]byte, error) {
	out := resp.EncodeBulkString(bytes.Join(args, []byte("")))
	return out, nil
}
