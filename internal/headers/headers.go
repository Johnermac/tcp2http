package headers

import (
	"bytes"
	"regexp"
	"strings"

	"github.com/pingcap/errors"
)

type Headers map[string]string

const allowedHeaderPattern = `^[A-Za-z0-9!#$%&'*+-.^_` + "`" + `|~]+$`

var headerKeyRegex = regexp.MustCompile(allowedHeaderPattern)

func NewHeaders() Headers {
	return Headers{}
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {

	if bytes.HasPrefix(data, []byte("\r\n")) {
		return 2, true, nil
	}

	i := bytes.Index(data, []byte{'\r', '\n'})

	if i == -1 {
		return 0, false, nil
	}

	// Empty line = end of headers
	if i == 0 {
		return 2, true, nil
	}

	lineBytes := data[:i]

	// Reject leading whitespace
	if len(lineBytes) > 0 && (lineBytes[0] == ' ' || lineBytes[0] == '\t') {
		return 0, false, errors.New("malformed header: leading whitespace")
	}

	colon := bytes.IndexByte(lineBytes, ':')

	if colon == -1 {
		return 0, false, errors.New("malformed header: missing colon")
	}

	if colon > 0 && lineBytes[colon-1] == ' ' {
		return 0, false, errors.New("malformed header: space before colon")
	}

	key := string(lineBytes[:colon])

	if key == "" {
		return 0, false, errors.New("malformed header: empty field-name")
	}

	if !headerKeyRegex.MatchString(key) {
		return 0, false, errors.New("malformed header: invalid characters in field-name")
	}

	value := string(bytes.TrimSpace(lineBytes[colon+1:]))

	// If header exists → append ", " + value
	if existing, ok := h[strings.ToLower(key)]; ok {
		value = existing + ", " + value
	}

	h.Set(key, value)
	return i + 2, false, nil

}

func (h Headers) Set(key, value string) {
	h[strings.ToLower(key)] = value
}

func (h Headers) Get(key string) (string, bool) {
	value, ok := h[strings.ToLower(key)]
	return value, ok
}

func (h Headers) Del(key string) (string, bool) {
	k := strings.ToLower(key)

	value, ok := h[k]
	if !ok {
		return "", false
	}

	delete(h, k)
	return value, true
}
