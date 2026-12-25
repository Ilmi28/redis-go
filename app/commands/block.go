package commands

import (
	"sync"
	"time"
)

type Block struct {
	Args      [][]byte
	Context   CommandContext
	Timeout   time.Duration
	Condition func(ctx CommandContext) bool
	Exec      func(args [][]byte, ctx CommandContext) ([]byte, error)
}

type BlockRegistry struct {
	mu     sync.Mutex
	Blocks []Block
}

func (reg *BlockRegistry) CreateBlock(block Block) {
	reg.mu.Lock()
	defer reg.mu.Unlock()

	reg.Blocks = append(reg.Blocks, block)
}

func (reg *BlockRegistry) ExecuteBlocks() {
	reg.mu.Lock()
	defer reg.mu.Unlock()
	for i, block := range reg.Blocks {
		condition := block.Condition
		if condition(block.Context) {
			result, err := block.Exec(block.Args, block.Context)
			if err == nil {
				block.Context.Writer.Write(result)
				reg.Blocks = append(reg.Blocks[:i], reg.Blocks[i+1:]...)
			}
		}
	}

}
