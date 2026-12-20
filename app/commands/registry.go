package commands

type Command interface {
	Run(args [][]byte) ([]byte, error)
}

type CommandRegistry struct {
	commands map[string]Command
}

func InitializeCommandRegisty() *CommandRegistry {
	commands := make(map[string]Command)
	commands["ping"] = PingCommand{}
	commands["echo"] = EchoCommand{}
	registry := CommandRegistry{
		commands: commands,
	}
	return &registry
}

func (r *CommandRegistry) GetCommand(name string) (Command, bool) {
	cmd, ok := r.commands[name]
	return cmd, ok
}
