package response

import (
	"fmt"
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

func (w *Writer) WriteChunkedBody(p []byte) (int, error) {
	if w.writerState != writerStateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.writerState)
	}

	n := len(p)
	hexLen := fmt.Sprintf("%x", n)
	if _, err := w.writer.Write([]byte(hexLen + "\r\n")); err != nil {
		return 0, err
	}

	if _, err := w.writer.Write(p); err != nil {
		return 0, err
	}

	if _, err := w.writer.Write([]byte("\r\n")); err != nil {
		return 0, err
	}

	return n, nil
}

func (w *Writer) WriteChunkedBodyDone() (int, error) {
	return w.writer.Write([]byte("0\r\n\r\n"))
}
