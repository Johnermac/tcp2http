package headers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestHeadersParse(t *testing.T) {
	// Test: Valid single header
	headers := NewHeaders()
	data := []byte("Host: localhost:42069\r\n\r\n")
	n, done, err := headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, 23, n)
	assert.False(t, done)

	// Test: Invalid spacing header (space before colon is illegal)
	headers = NewHeaders()
	data = []byte("       Host : localhost:42069       \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Valid multiple headers (incremental parsing)
	headers = NewHeaders()
	data = []byte("Host: localhost:42069\r\nUser-Agent: TestAgent\r\n\r\n")
	totalBytes := 0
	for {
		n, done, err = headers.Parse(data[totalBytes:])
		require.NoError(t, err)
		totalBytes += n
		if done {
			break
		}
	}
	require.NotNil(t, headers)
	assert.Equal(t, "localhost:42069", headers["host"])
	assert.Equal(t, "testagent", headers["user-agent"])
	assert.Equal(t, 48, totalBytes)

	// Test: Malformed header (missing colon)
	headers = NewHeaders()
	data = []byte("Host localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Valid header with extra spaces in value
	headers = NewHeaders()
	data = []byte("Content-Type:    text/html; charset=UTF-8    \r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "text/html; charset=utf-8", headers["content-type"])
	assert.Equal(t, 47, n)
	assert.False(t, done)

	// Test: Header key capitalization is ignored
	headers = NewHeaders()
	data = []byte("cOnTeNt-LeNgTh: 1234\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.NoError(t, err)
	require.NotNil(t, headers)
	assert.Equal(t, "1234", headers["content-length"])
	assert.Equal(t, 22, n)
	assert.False(t, done)

	// Test: Invalid characters in header key
	headers = NewHeaders()
	data = []byte("Host@: localhost:42069\r\n\r\n")
	n, done, err = headers.Parse(data)
	require.Error(t, err)
	assert.Equal(t, 0, n)
	assert.False(t, done)

	// Test: Repeated headers are combined with commas
	headers = NewHeaders()
	data = []byte(
		"Set-Person: lane-loves-go\r\n" +
			"Set-Person: prime-loves-zig\r\n" +
			"Set-Person: tj-loves-ocaml\r\n" +
			"\r\n",
	)
	total := 0
	for {
		n, done, err := headers.Parse(data[total:])
		require.NoError(t, err)
		total += n
		if done {
			break
		}
	}
	assert.Equal(
		t,
		"lane-loves-go, prime-loves-zig, tj-loves-ocaml",
		headers["set-person"],
	)

}
