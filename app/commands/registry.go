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
	commands["PING"] = PingCommand{}
	commands["ECHO"] = EchoCommand{}
	commands["GET"] = GetCommand{}
	commands["SET"] = SetCommand{}
	commands["RPUSH"] = RPushCommand{}
	commands["LPUSH"] = LPushCommand{}
	commands["LRANGE"] = LRangeCommand{}
	commands["LLEN"] = LLenCommand{}
	commands["LPOP"] = LPopCommand{}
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
