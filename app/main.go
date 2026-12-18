package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	conn, _ := l.Accept()
	reader := bufio.NewReader(conn)

	for {
		line, _ := reader.ReadString('\n')
		if strings.TrimSpace(line) == "PING" {
			conn.Write([]byte("+PONG\r\n"))
		}
	}
}
