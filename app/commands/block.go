package commands

import (
	"sync"
	"time"

	"github.com/codecrafters-io/redis-starter-go/app/resp"
)

type Status int

type Block struct {
	Args      [][]byte
	Context   CommandContext
	Timeout   int64
	Condition func(ctx CommandContext) bool
	Exec      func(args [][]byte, ctx CommandContext) ([]byte, error)
	Done      bool
	mu        sync.Mutex
}

type BlockRegistry struct {
	mu     sync.Mutex
	Blocks []*Block
}

func (reg *BlockRegistry) CreateBlock(block *Block) {
	reg.mu.Lock()
	reg.Blocks = append(reg.Blocks, block)
	reg.mu.Unlock()
	if block.Timeout > 0 {
		defer block.mu.Unlock()
		if !block.Condition(block.Context) {
			time.Sleep(getRemainingMs(block.Timeout))
			block.mu.Lock()
			if block.Done {
				return
			}
			block.Done = true
			block.Context.Writer.Write(resp.Array(nil))
		} else {
			block.mu.Lock()
			if block.Done {
				return
			}
			block.Done = true
			result, _ := block.Exec(block.Args, block.Context)
			block.Context.Writer.Write(result)
			return
		}
	}
}

func (reg *BlockRegistry) ExecuteBlocks() {
	reg.mu.Lock()
	blocks := append([]*Block(nil), reg.Blocks...)
	reg.mu.Unlock()
	for _, block := range blocks {
		condition := block.Condition(block.Context)
		block.mu.Lock()
		canExecute := condition && !block.Done && (getRemainingMs(block.Timeout) > 0 || block.Timeout == 0)
		if canExecute {
			block.Done = true
			result, _ := block.Exec(block.Args, block.Context)
			block.Context.Writer.Write(result)
		}
		block.mu.Unlock()

	}
}

func GetTimeoutFromSeconds(seconds float64) int64 {
	if seconds == 0 {
		return 0
	}
	return time.Now().UnixMilli() + int64(seconds*1000)
}

func getRemainingMs(timeout int64) time.Duration {
	remainingMs := timeout - time.Now().UnixMilli()
	return time.Duration(remainingMs) * time.Millisecond
}
