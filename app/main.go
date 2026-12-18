package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

var wg sync.WaitGroup

func main() {
	listener, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}

	for {
		conn, _ := listener.Accept()
		wg.Add(1)
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	reader := bufio.NewReader(conn)
	for {
		line, error := reader.ReadString('\n')
		if error != nil {
			break
		}
		if strings.TrimSpace(line) == "PING" {
			conn.Write([]byte("+PONG\r\n"))
		}
	}
	conn.Close()
	wg.Done()
}
