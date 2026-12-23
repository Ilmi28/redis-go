package main

import (
	"bufio"
	"bytes"
	"fmt"
	"net"
	"os"
	"sync"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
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
	var cmdReg *commands.CommandRegistry = commands.InitializeCommandRegisty()
	var storage *storage.Storage = storage.CreateNew()
	ctx := commands.CommandContext{
		Storage:         storage,
		CommandRegistry: cmdReg,
	}
	for {
		conn, _ := listener.Accept()
		wg.Add(1)
		go handleConnection(conn, ctx)
	}
}

func handleConnection(conn net.Conn, ctx commands.CommandContext) {
	reader := bufio.NewReader(conn)
	for {
		buf := make([]byte, 4096)
		n, error := reader.Read(buf)
		if error != nil {
			break
		}
		parts, err := resp.ParseIntoParts(buf[:n])
		if err != nil {
			fmt.Println(err.Error())
			continue
		}
		cmd := bytes.ToLower(parts[0])
		var args [][]byte
		if len(parts) < 2 {
			args = [][]byte{}
		} else {
			args = parts[1:]
		}
		cmdExec, ok := ctx.CommandRegistry.GetCommand(string(cmd))
		if ok {
			result, err := cmdExec.Run(args, ctx)
			if err != nil {
				fmt.Println(err.Error())
			}
			conn.Write(result)
		}
	}
	conn.Close()
	wg.Done()
}
