package response

import (
	"encoding/hex"
	"fmt"
	"io"
	"strconv"
	"tcp2http/internal/headers"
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
	writerStateTrailers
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
	if w.writerState != writerStateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.writerState)
	}

	w.writerState = writerStateTrailers

	return w.writer.Write([]byte("0\r\n"))
}

func (w *Writer) WriteHeaders(headers headers.Headers) error {
	if w.writerState != writerStateHeaders {
		return fmt.Errorf("cannot write headers in state %d", w.writerState)
	}

	for key, value := range headers {
		_, err := fmt.Fprintf(w.writer, "%s: %s\r\n", key, value)
		if err != nil {
			return err
		}
	}
	_, err := fmt.Fprint(w.writer, "\r\n")
	w.writerState = writerStateBody
	return err
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.writerState != writerStateBody {
		return 0, fmt.Errorf("cannot write body in state %d", w.writerState)
	}
	return w.writer.Write(p)
}

func (w *Writer) WriteTrailers(sum []byte, size int) error {
	if w.writerState != writerStateTrailers {
		return fmt.Errorf("cannot write trailers in state %d", w.writerState)
	}

	t := headers.NewHeaders()
	t.Set("X-Content-SHA256", hex.EncodeToString(sum))
	t.Set("X-Content-Length", strconv.Itoa(size))

	for key, value := range t {
		if len(value) == 0 {
			continue
		}
		if _, err := fmt.Fprintf(w.writer, "%v: %v\r\n", key, value); err != nil {
			return err
		}
	}

	// end of message
	_, err := fmt.Fprint(w.writer, "\r\n")

	return err

}
