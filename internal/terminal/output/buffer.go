package output

import (
	"sync"
)

const bufferLimit = 4 * 1024 * 1024

type Buffer struct {
	mu   sync.Mutex
	data []byte
	base int64
}

func (b *Buffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data = append(b.data, p...)
	if n := len(b.data) - bufferLimit; n > 0 {
		b.base += int64(n)
		b.data = append([]byte(nil), b.data[n:]...)
	}
	return len(p), nil
}
func (b *Buffer) Read(cursor int64) (string, int64, bool) {
	b.mu.Lock()
	defer b.mu.Unlock()
	lost := cursor < b.base
	if lost {
		cursor = b.base
	}
	end := b.base + int64(len(b.data))
	if cursor > end {
		cursor = end
	}
	n := end - cursor
	if n > 65536 {
		n = 65536
	}
	return string(b.data[cursor-b.base : cursor-b.base+n]), cursor + n, lost
}

func (b *Buffer) Stats() (total, discarded int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.base + int64(len(b.data)), b.base
}
