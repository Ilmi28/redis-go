package resp

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
)

func EncodeBulkString(input []byte) []byte {
	encoded := fmt.Sprintf("$%d\r\n%s\r\n", len(input), input)
	return []byte(encoded)
}

func EncodeSimpleString(input []byte) []byte {
	encoded := fmt.Sprintf("+%s\r\n", input)
	return []byte(encoded)
}

func ParseIntoParts(input []byte) ([][]byte, error) {
	if bytes.HasPrefix(input, []byte("+")) {
		return [][]byte{input[1:]}, nil
	} else if bytes.HasPrefix(input, []byte("*")) {
		return parseArray(input)
	} else {
		return [][]byte{input}, nil
	}
}

func parseArray(input []byte) ([][]byte, error) {
	elNum, cursor, err := getLength(1, input)
	if err != nil {
		return nil, errors.New("Invalid number of elements.")
	}
	out := make([][]byte, 0, elNum)
	for range elNum {
		cursor += 3
		if input[cursor-1] != '$' {
			return nil, errors.New("Invalid argument length prefix.")
		}
		argLen, nextCursor, err := getLength(cursor, input)
		cursor = nextCursor
		if err != nil {
			return nil, errors.New("Invalid argument length.")
		}
		cursor += 2
		out = append(out, input[cursor:cursor+argLen])
		cursor += argLen

	}
	return out, nil

}

func getLength(startIndex int, input []byte) (int, int, error) {
	endIndex := startIndex
	for i := startIndex; i < len(input)-1; i++ {
		if input[i] == '\r' && input[i+1] == '\n' {
			break
		}
		endIndex++
	}
	length, err := strconv.Atoi(string(input[startIndex:endIndex]))
	return length, endIndex, err
}
