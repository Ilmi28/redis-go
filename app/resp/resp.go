package resp

import (
	"fmt"
	"strings"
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

func Array(array [][]byte) []byte {
	if array == nil {
		return []byte("*-1\r\n")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(array))
	for _, el := range array {
		fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(el), el)
	}
	return []byte(b.String())
}

func RecursiveArray(array []RecursiveArrayElement) []byte {
	if array == nil {
		return []byte("*-1\r\n")
	}
	var b strings.Builder
	fmt.Fprintf(&b, "*%d\r\n", len(array))
	for _, el := range array {
		if el.Type == RespText {
			fmt.Fprintf(&b, "$%d\r\n%s\r\n", len(el.Value), el.Value)
		} else if el.Type == RespArray {
			fmt.Fprintf(&b, string(el.Value))
		}
	}
	return []byte(b.String())
}

func SimpleError(err error) []byte {
	encoded := fmt.Sprintf("-ERR %s\r\n", err.Error())
	return []byte(encoded)
}

type RecursiveArrayElement struct {
	Value []byte
	Type  RecursiveElementType
}

type RecursiveElementType int

const (
	RespText RecursiveElementType = iota
	RespArray
)
