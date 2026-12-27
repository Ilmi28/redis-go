package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"sync"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/connio"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

var wg sync.WaitGroup

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	var cmdReg *commands.CommandRegistry = InitializeCommandRegisty()
	blockRegistry := commands.BlockRegistry{}
	var storage *storage.Storage = storage.CreateNew()
	for {
		conn, _ := listener.Accept()
		wg.Add(1)
		ctx := commands.CommandContext{
			Storage:         storage,
			CommandRegistry: cmdReg,
			BlockRegistry:   &blockRegistry,
			Writer: &connio.Writer{
				Conn: conn,
			},
		}
		go handleConnection(ctx)
	}
}

func handleConnection(ctx commands.CommandContext) {
	defer ctx.Writer.Close()
	defer wg.Done()
	reader := bufio.NewReader(ctx.Writer.Conn)
	for {
		cmd, args, err := connio.ParseCommand(reader)
		if err != nil {
			ctx.Writer.Write(resp.SimpleError(err))
			return
		}
		cmdExec, err := ctx.CommandRegistry.GetCommand(string(cmd))
		if err != nil {
			ctx.Writer.Write(resp.SimpleError(err))
			continue
		}
		result, err := cmdExec.Run(args, ctx)
		if err != nil {
			ctx.Writer.Write(resp.SimpleError(err))
			fmt.Println(err.Error())
			continue
		}
		ctx.BlockRegistry.ExecuteBlocks()
		ctx.Writer.Write(result)
	}
}
