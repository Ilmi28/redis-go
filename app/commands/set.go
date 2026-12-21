package commands

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type SetCommand struct{}

func (SetCommand) Run(args [][]byte, ctx CommandContext) ([]byte, error) {
	if len(args) != 2 {
		return nil, errors.New("SET command must contain 2 arguments.")
	}
	ctx.Storage.Set(args[0], args[1])
	return resp.SimpleString([]byte("OK")), nil
}
