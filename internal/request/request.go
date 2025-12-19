package request

import (
	"bytes"
	"fmt"
	"io"
	"strconv"
	"strings"

	"tcp2http/internal/headers"

	"github.com/pingcap/errors"
)

type requestState int

type Request struct {
	RequestLine RequestLine
	State       requestState
	Headers     headers.Headers
	Body        []byte
	ContentLen  int
	BodyRead    int
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

const (
	requestStateInitialized requestState = iota
	requestStateParsingHeaders
	requestStateParsingBody
	requestStateDone
)

const bufferSize = 8

func RequestFromReader(reader io.Reader) (*Request, error) {
	
	buf := make([]byte, bufferSize)
	readToIndex := 0

	r := &Request{
		State: requestStateInitialized,
		Headers: headers.NewHeaders(),
	}

	

	for r.State != requestStateDone {
		if readToIndex >= len(buf) {
			newBuf := make([]byte, len(buf)*2)
			copy(newBuf, buf)
			buf = newBuf
		}

		n, err := reader.Read(buf[readToIndex:])
		if err != nil {
			if err == io.EOF {
				// Case 1: clean connection close, no request sent
				if readToIndex == 0 && r.State == requestStateInitialized {
					return nil, nil
				}

				// Case 2: body shorter than Content-Length
				if r.State == requestStateParsingBody && r.BodyRead < r.ContentLen {
					return nil, fmt.Errorf("incomplete request: body shorter than Content-Length")
				}

				// If we've read some bytes but the request isn't done, that's an error
				if r.State != requestStateDone {
					return nil, fmt.Errorf("incomplete request, in state: %d, read n bytes on EOF: %d", r.State, n)
				}
				break
			}
			return nil, err
		}
		readToIndex += n

		bytesConsumed, err := r.parse(buf[:readToIndex])
		if err != nil {
			return nil, err
		}

		if bytesConsumed > 0 {
			copy(buf, buf[bytesConsumed:readToIndex])
			readToIndex -= bytesConsumed
		}

		if r.State == requestStateDone && readToIndex > 0 {
			return nil, errors.New("body longer than Content-Length")
		}

	}
	return r, nil
}

func (r *Request) parse(data []byte) (int, error) {
	

	total := 0
	for r.State != requestStateDone {
		n, err := r.parseSingle(data[total:])
		if err != nil {
			return 0, err
		}
		total += n
		if n == 0 {
			return total, nil
		}
	}
	return total, nil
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

func (r *Request) parseSingle(data []byte) (int, error) {
	
	switch r.State {
	case requestStateInitialized:
		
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
	case requestStateParsingHeaders:
		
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

		// Check for Content-Length header to determine if we need to read a body
		if contentLengthStr, ok := r.Headers.Get("content-length"); ok {

			// Content-Length parsing (MANDATORY)
				cl, err := strconv.Atoi(contentLengthStr)
				if err != nil || cl < 0 {
					return 0, errors.New("invalid Content-Length")
				}
				r.ContentLen = cl

        if r.ContentLen > 0 {
            r.Body = make([]byte, 0, r.ContentLen)
            r.State = requestStateParsingBody
            return totalBytesConsumed, nil
        }
        // Content-Length == 0 → no body
    }
    // either no header or length == 0
    r.State = requestStateDone
    return totalBytesConsumed, nil

	case requestStateParsingBody:
		
		// Check for Content-Length header to determine if we need to read a body

		if r.ContentLen > 0 {
			// We have a body to read

			remaining := r.ContentLen - r.BodyRead
			if remaining == 0 {
				r.State = requestStateDone
				return 0, nil
			}

			available := len(data)
			toCopy := available
			if toCopy > remaining {
				toCopy = remaining
			}

			r.Body = append(r.Body, data[:toCopy]...)
			r.BodyRead += toCopy

			if r.BodyRead > r.ContentLen {
				return 0, errors.New("body longer than Content-Length")
			}

			if r.BodyRead == r.ContentLen {
				r.State = requestStateDone
			}

			return toCopy, nil
		}
	case requestStateDone:		
			return 0, nil
	default:
		return 0, fmt.Errorf("unknown state: %d", r.State)
	}
	return 0, nil
}
