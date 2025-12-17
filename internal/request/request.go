package request

import (
	"bytes"
	"fmt"
	"io"
	"strings"

	"tcp2http/internal/headers"

	"github.com/pingcap/errors"
)

type Request struct {
	RequestLine RequestLine
	State       int
	Headers     headers.Headers
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

const (
	stateInitialized = iota
	requestStateDone
	requestStateParsingHeaders
)

const bufferSize = 8

func (r *Request) parse(data []byte) (int, error) {
	if r.State == stateInitialized {
		requestLine, bytesConsumed, err := parseRequestLine(data)
		if err != nil {
			return 0, err
		}
		if requestLine == nil {
			return 0, nil
		}
		r.RequestLine = *requestLine
		r.State = requestStateParsingHeaders
		return bytesConsumed, nil
	}

	if r.State == requestStateParsingHeaders {
		if r.Headers == nil {
			r.Headers = headers.NewHeaders()
		}

		totalBytesConsumed := 0
		for {
			n, done, err := r.Headers.Parse(data[totalBytesConsumed:])
			if err != nil {
				return 0, err
			}
			totalBytesConsumed += n
			if done {
				break
			}
			if n == 0 {
				// Need more data
				return totalBytesConsumed, nil
			}
		}
		r.State = requestStateDone
		return totalBytesConsumed, nil
	}

	if r.State == requestStateDone {
		// No further parsing needed
		return 0, errors.New("error: trying to read data in a done state")
	}

	return 0, errors.New("error: unknown state")
}

func RequestFromReader(reader io.Reader) (*Request, error) {

	buf := make([]byte, bufferSize)
	readToIndex := 0

	req := &Request{
		State: stateInitialized,
	}

	for req.State != requestStateDone {
		if readToIndex >= len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		n, err := reader.Read(buf[readToIndex:])
		if err != nil {
			if err == io.EOF {
				// no more bytes coming; just stop reading
				break
			}
			return nil, err
		}
		readToIndex += n

		bytesConsumed, err := req.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}

		if bytesConsumed > 0 {
			copy(buf, buf[bytesConsumed:readToIndex])
			readToIndex -= bytesConsumed
		}
	}
	return req, nil
}

func parseRequestLine(data []byte) (*RequestLine, int, error) {
	crlf := []byte{'\r', '\n'}
	index := bytes.Index(data, crlf)
	if index == -1 {
		return nil, 0, nil
	}

	bytesConsumed := index + 2

	lineBytes := data[:index]

	line := string(lineBytes)
	//line := strings.Split(string(data), "\r\n")[0]

	//requestLineEnd := "\r\n"
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return nil, 0, fmt.Errorf("invalid request line: %s", line)
	}

	if parts[0] != "GET" && parts[0] != "POST" {
		return nil, 0, fmt.Errorf("unsupported method: %s", parts[0])
	}

	httpVersionParts := strings.Split(parts[2], "/")
	if len(httpVersionParts) != 2 || httpVersionParts[0] != "HTTP" {
		return nil, 0, fmt.Errorf("invalid HTTP version format: %s", parts[2])
	}

	// Extracted version (e.g., "1.1")
	versionNumber := httpVersionParts[1]

	if versionNumber != "1.1" {
		return nil, 0, fmt.Errorf("unsupported HTTP version: %s", versionNumber)
	}

	return &RequestLine{
		Method:        parts[0],
		RequestTarget: parts[1],
		HttpVersion:   versionNumber,
	}, bytesConsumed, nil
}
