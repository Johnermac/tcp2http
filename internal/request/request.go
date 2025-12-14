package request

import (
	"fmt"
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {

	b, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}

	//fmt.Printf("%s", b)
	lines := strings.Split(string(b), "\r\n")
	if len(lines) < 1 {
		return nil, fmt.Errorf("no request line found")
	}

	requestLine, err := parseRequestLine(lines[0])
	if err != nil {
		return nil, err
	}

	return &Request{
		RequestLine: *requestLine,
	}, nil

}

func parseRequestLine(line string) (*RequestLine, error) {
	//requestLineEnd := "\r\n"
	parts := strings.Split(line, " ")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid request line: %s", line)
	}

	if parts[0] != "GET" && parts[0] != "POST" {
		return nil, fmt.Errorf("unsupported method: %s", parts[0])
	}

	httpVersionParts := strings.Split(parts[2], "/")
	if len(httpVersionParts) != 2 || httpVersionParts[0] != "HTTP" {
		return nil, fmt.Errorf("invalid HTTP version format: %s", parts[2])
	}

	// Extracted version (e.g., "1.1")
	versionNumber := httpVersionParts[1]

	if versionNumber != "1.1" {
		return nil, fmt.Errorf("unsupported HTTP version: %s", versionNumber)
	}

	return &RequestLine{
		Method:        parts[0],
		RequestTarget: parts[1],
		HttpVersion:   versionNumber,
	}, nil
}
