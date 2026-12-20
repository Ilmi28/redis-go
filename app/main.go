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
)

var wg sync.WaitGroup

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	var cmdReg *commands.CommandRegistry = commands.InitializeCommandRegisty()
	for {
		conn, _ := listener.Accept()
		wg.Add(1)
		go handleConnection(conn, cmdReg)
	}
}

func handleConnection(conn net.Conn, cmdReg *commands.CommandRegistry) {
	reader := bufio.NewReader(conn)
	for {
		buf := make([]byte, 4096)
		n, error := reader.Read(buf)
		if error != nil {
			break
		}
		parts, err := resp.ParseIntoParts(buf[:n])
		if err != nil {
			conn.Write([]byte(err.Error()))
			continue
		}
		for i := range parts {
			parts[i] = bytes.TrimSpace(parts[i])
		}
		cmd := bytes.ToLower(parts[0])
		var args [][]byte
		if len(parts) < 2 {
			args = [][]byte{}
		} else {
			args = parts[1:]
		}
		cmdExec, ok := cmdReg.GetCommand(string(cmd))
		if ok {
			result, _ := cmdExec.Run(args)
			conn.Write(result)
		}
	}
	conn.Close()
	wg.Done()
}
