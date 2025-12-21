package response

import (
	"io"
)

type Writer struct {
	writerState WriterState
	writer      io.Writer
}

type WriterState int

const (
	writerStateStatusLine WriterState = iota
	writerStateHeaders
	writerStateBody
)

func NewWriter(w io.Writer) *Writer {
	return &Writer{
		writerState: writerStateStatusLine,
		writer:      w,
	}
}
