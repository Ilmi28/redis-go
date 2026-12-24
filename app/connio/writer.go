package connio

import (
	"net"
	"sync"
)

type Writer struct {
	mu     sync.Mutex
	Conn   net.Conn
	closed bool
}

func (writer *Writer) Write(b []byte) error {
	if len(b) == 0 {
		return nil
	}
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if writer.closed {
		return net.ErrClosed
	}
	_, err := writer.Conn.Write(b)
	return err
}

func (writer *Writer) Close() error {
	writer.mu.Lock()
	defer writer.mu.Unlock()
	if writer.closed {
		return nil
	}
	writer.closed = true
	return writer.Conn.Close()
}
