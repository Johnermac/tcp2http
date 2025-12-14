package request

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRequestLineParse(t *testing.T) {
	// Test: Good GET Request line
	r, err := RequestFromReader(strings.NewReader("GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

	// Test: Good GET Request line with path
	r, err = RequestFromReader(strings.NewReader("GET /coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
	require.NoError(t, err)
	require.NotNil(t, r)
	assert.Equal(t, "GET", r.RequestLine.Method)
	assert.Equal(t, "/coffee", r.RequestLine.RequestTarget)
	assert.Equal(t, "1.1", r.RequestLine.HttpVersion)

	// Test: Invalid number of parts in request line
	_, err = RequestFromReader(strings.NewReader("/coffee HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
	require.Error(t, err)

// Test: Unsupported method (PATCH)
r, err = RequestFromReader(strings.NewReader("PATCH / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
require.Error(t, err) // Expect an error
require.Nil(t, r)      // Expect the request object to be nil
assert.Contains(t, err.Error(), "unsupported method: PATCH")

	//Test: Invalid HTTP version format
	r, err = RequestFromReader(strings.NewReader("GET / HTTP/2.0\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
	require.Error(t, err)
	require.Nil(t, r)	
	assert.Contains(t, err.Error(), "unsupported HTTP version: 2.0")

	// Test: No request line
	_, err = RequestFromReader(strings.NewReader("\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n"))
	require.Error(t, err)

	// Test: Empty input
	_, err = RequestFromReader(strings.NewReader(""))
	require.Error(t, err)

	// Test: Out of order headers
	r, err = RequestFromReader(strings.NewReader("/ GET HTTP/1.1\r\nUser-Agent: curl/7.81.0\r\nHost: localhost:42069\r\nAccept: */*\r\n\r\n"))
	require.Error(t, err)
	require.Nil(t, r)
	assert.Contains(t, err.Error(), "unsupported method: /")

}
