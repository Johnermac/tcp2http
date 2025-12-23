package response

import (
	"strconv"
	"tcp2http/internal/headers"
)

func GetDefaultHeaders(contentLen int) headers.Headers {
	h := headers.NewHeaders()
	h.Set("Content-Length", strconv.Itoa(contentLen))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	return h
}

func HandlerHelperResponse(w *Writer, status StatusCode, body []byte) {
	w.WriteStatusLine(status)
	headers := GetDefaultHeaders(len(body))
	headers.Set("Content-Type", "text/html")
	w.WriteHeaders(headers)
	w.WriteBody(body)
}
