package handlers

import (
	"errors"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type RPushCommand struct{}

func (RPushCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	return handlePush(args, ctx.Storage, false)
}

type LPushCommand struct{}

func (LPushCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	return handlePush(args, ctx.Storage, true)
}

func handlePush(args [][]byte, s *storage.Storage, left bool) ([]byte, error) {
	if len(args) < 2 {
		return nil, errors.New("PUSH: command must have at least 2 arguments.")
	}
	key := args[0]
	existing, found := s.Get(key)
	if found && existing.Type == storage.Array {
		appended, length := appendToExisting(args, existing.Items, left)
		existing.Items = appended
		s.Set(key, existing)
		return resp.Integer(length), nil
	} else {
		appended, length := appendToExisting(args, [][]byte{}, left)
		s.Set(key, storage.Entry{
			Type:  storage.Array,
			Items: appended,
		})
		return resp.Integer(length), nil
	}
}

func appendToExisting(args [][]byte, items [][]byte, left bool) ([][]byte, int) {
	for i := 1; i < len(args); i++ {
		if left {
			items = append([][]byte{args[i]}, items...)
		} else {
			items = append(items, args[i])
		}
	}
	return items, len(items)
}
