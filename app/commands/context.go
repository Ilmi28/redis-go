package commands

import (
	"errors"
	"fmt"

	"github.com/codecrafters-io/redis-starter-go/app/connio"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type CommandContext struct {
	Storage         *storage.Storage
	CommandRegistry *CommandRegistry
	BlockRegistry   *BlockRegistry
	Writer          *connio.Writer
}

type Command interface {
	Run(args [][]byte, ctx CommandContext) ([]byte, error)
}

type CommandRegistry struct {
	Commands map[string]Command
}

func InitializeCommandRegisty() *CommandRegistry {
	commands := make(map[string]Command)
	commands[PingCmd] = PingCommand{}
	commands[EchoCmd] = EchoCommand{}
	commands[GetCmd] = GetCommand{}
	commands[SetCmd] = SetCommand{}
	commands[RPushCmd] = RPushCommand{}
	commands[LPushCmd] = LPushCommand{}
	commands[LRangeCmd] = LRangeCommand{}
	commands[LLenCmd] = LLenCommand{}
	commands[LPopCmd] = LPopCommand{}
	commands[BLPopCmd] = BLPopCommand{}
	registry := CommandRegistry{
		Commands: commands,
	}
	return &registry
}

func (r *CommandRegistry) GetCommand(name string) (Command, error) {
	cmd, ok := r.Commands[name]
	if ok {
		return cmd, nil
	} else {
		msg := fmt.Sprintf("Command %s not found", name)
		return nil, errors.New(msg)
	}
}
