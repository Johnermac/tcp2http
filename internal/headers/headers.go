package headers

import (
	"bytes"
	"strings"

	"github.com/pingcap/errors"
)

type Headers map[string]string

func NewHeaders() Headers {
    return Headers{}
}

func (h Headers) Parse(data []byte) (n int, done bool, err error) {

	if len(data) >= 2 && data[0] == '\r' && data[1] == '\n' {
		return 2, true, nil
	}

	i := bytes.Index(data, []byte{'\r', '\n'})
	
	if i != -1 {
		lineBytes := data[:i]
		line := string(lineBytes)
		ci := strings.Index(line, ":")
		rawKey := line[:ci]

		// if the raw key contains any spaces, it's invalid
		if strings.Contains(rawKey, " ") {
				return 0, false, errors.New("malformed header: spaces in field-name")
		}

		if ci == -1 {
			return 0, false, errors.New("malformed header: missing colon")
		}

		if ci > 0 && line[ci-1] == ' ' {
			return 0, false, errors.New("malformed header: space before colon")
		}
		
		key := strings.TrimSpace(line[:ci])
		value := strings.TrimSpace(line[ci+1:])
		h[key] = value
		
		return i + 2, false, nil
	}
	return 0, false, nil
}