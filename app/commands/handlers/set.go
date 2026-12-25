package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/commands"
	"github.com/codecrafters-io/redis-starter-go/app/resp"
	"github.com/codecrafters-io/redis-starter-go/app/storage"
)

type SetCommand struct{}

func (SetCommand) Run(args [][]byte, ctx commands.CommandContext) ([]byte, error) {
	if len(args) < 2 {
		return nil, errors.New("SET command must contain at least 2 arguments.")
	}
	entry := storage.Entry{
		Type:  storage.Text,
		Value: args[1],
	}
	for i := 2; i < len(args); i++ {
		opt := string(bytes.ToUpper(args[i]))
		switch opt {
		case "PX", "EX":
			multiplier := int64(1)
			if opt == "EX" {
				multiplier = 1000
			}
			expiryMs, err := parseExpiry(args, i, multiplier, opt)
			if err != nil {
				return nil, err
			}
			entry.Expiry = time.Now().UnixMilli() + expiryMs
			i++
		default:
			return nil, errors.New("SET: invalid arguments.")
		}

	}
	ctx.Storage.Set(args[0], entry)
	return resp.SimpleString([]byte("OK")), nil
}

func parseExpiry(args [][]byte, i int, multiplier int64, opt string) (int64, error) {
	if i+1 >= len(args) {
		return 0, fmt.Errorf("SET: %s argument requires expiry argument.", opt)
	}
	parsed, err := strconv.ParseInt(string(args[i+1]), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("SET: %s argument must be proper integer.", opt)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("SET: %s argument must be positive.", opt)
	}
	if parsed > math.MaxInt64/multiplier {
		return 0, fmt.Errorf("SET: %s argument overflows expiry.", opt)
	}
	return parsed * multiplier, nil
}
