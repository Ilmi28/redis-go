package commands

import "github.com/codecrafters-io/redis-starter-go/app/storage"

type CommandContext struct {
	Storage         *storage.Storage
	CommandRegistry *CommandRegistry
}

type Command interface {
	Run(args [][]byte, ctx CommandContext) ([]byte, error)
}

type CommandRegistry struct {
	Commands map[string]Command
}

func InitializeCommandRegisty() *CommandRegistry {
	commands := make(map[string]Command)
	commands["ping"] = PingCommand{}
	commands["echo"] = EchoCommand{}
	commands["get"] = GetCommand{}
	commands["set"] = SetCommand{}
	commands["rpush"] = RPushCommand{}
	commands["lpush"] = LPushCommand{}
	commands["lrange"] = LRangeCommand{}
	commands["llen"] = LLenCommand{}
	commands["lpop"] = LPopCommand{}
	registry := CommandRegistry{
		Commands: commands,
	}
	return &registry
}

func (r *CommandRegistry) GetCommand(name string) (Command, bool) {
	cmd, ok := r.Commands[name]
	return cmd, ok
}
