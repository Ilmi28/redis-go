package connio

import (
	"bufio"
	"bytes"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

func ParseCommand(reader *bufio.Reader) ([]byte, [][]byte, error) {
	buf := make([]byte, 4096)
	n, err := reader.Read(buf)
	if err != nil {
		return nil, nil, err
	}
	parts, err := resp.ParseIntoParts(buf[:n])
	if err != nil {
		return nil, nil, err
	}
	cmd := bytes.ToUpper(parts[0])
	var args [][]byte
	if len(parts) < 2 {
		args = [][]byte{}
	} else {
		args = parts[1:]
	}
	return cmd, args, nil
}
