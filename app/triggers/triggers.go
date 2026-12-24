package triggers

import "github.com/codecrafters-io/redis-starter-go/app/commands"

type CommandExec struct {
	Command commands.Command
	Args    [][]byte
	Context commands.CommandContext
}


