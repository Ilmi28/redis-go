package resp

import (
	"fmt"
)

func BulkString(input []byte) []byte {
	encoded := fmt.Sprintf("$%d\r\n%s\r\n", len(input), input)
	return []byte(encoded)
}

func NullBulkString() []byte {
	return []byte("$-1\r\n")
}

func SimpleString(input []byte) []byte {
	encoded := fmt.Sprintf("+%s\r\n", input)
	return []byte(encoded)
}

func Integer(number int) []byte {
	encoded := fmt.Sprintf(":%d\r\n", number)
	return []byte(encoded)
}
