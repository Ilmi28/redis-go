package main

import (
	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/commands/handlers"
)

func InitializeCommandRegisty() *commands.CommandRegistry {
	cmds := make(map[string]commands.Command)
	cmds[commands.PingCmd] = handlers.PingCommand{}
	cmds[commands.EchoCmd] = handlers.EchoCommand{}
	cmds[commands.GetCmd] = handlers.GetCommand{}
	cmds[commands.SetCmd] = handlers.SetCommand{}
	cmds[commands.RPushCmd] = handlers.RPushCommand{}
	cmds[commands.LPushCmd] = handlers.LPushCommand{}
	cmds[commands.LRangeCmd] = handlers.LRangeCommand{}
	cmds[commands.LLenCmd] = handlers.LLenCommand{}
	cmds[commands.LPopCmd] = handlers.LPopCommand{}
	cmds[commands.BLPopCmd] = handlers.BLPopCommand{}
	cmds[commands.TypeCmd] = handlers.TypeCommand{}
	cmds[commands.XAddCmd] = handlers.XAddCommand{}
	cmds[commands.XRangeCmd] = handlers.XRangeCommand{}
	cmds[commands.XReadCmd] = handlers.XReadCommand{}
	registry := commands.CommandRegistry{
		Commands: cmds,
	}
	return &registry
}
