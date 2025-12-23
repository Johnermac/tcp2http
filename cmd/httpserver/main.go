package main

import (
	"crypto/sha256"
	"io"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"tcp2http/internal/request"
	"tcp2http/internal/response"
	"tcp2http/internal/server"
)

const port = 42069

func main() {

	server, err := server.Serve(port, handler)
	if err != nil {
		log.Fatalf("Error starting server: %v", err)
	}
	defer server.Close()
	log.Println("Server started on port", port)

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	<-sigChan
	log.Println("Server gracefully stopped")
}

func handler(w *response.Writer, req *request.Request) {

	path := req.RequestLine.RequestTarget
	messageHTML := getMessageBody(path)
	body := []byte(messageHTML)

	switch {
	case path == "/yourproblem":
		response.HandlerHelperResponse(w, response.StatusBadRequest, body)
	case path == "/myproblem":
		response.HandlerHelperResponse(w, response.StatusInternalServerError, body)
	case strings.HasPrefix(path, "/httpbin/"):
		httpbinHandler(w, req.RequestLine)
	case path == "/video":
		videoHandler(w)
	default:
		response.HandlerHelperResponse(w, response.StatusOK, body)
	}
}

func videoHandler(w *response.Writer) {
	data, err := os.ReadFile("assets/vim.mp4")
	if err != nil {
		log.Fatal(err)
	}
	w.WriteStatusLine(response.StatusOK)
	headers := response.GetDefaultHeaders(len(data))
	headers.Set("Content-Type", "video/mp4")
	w.WriteHeaders(headers)

	_, writeErr := w.WriteBody(data)
	if writeErr != nil {
		return
	}

}

func httpbinHandler(w *response.Writer, path request.RequestLine) {
	rest, _ := strings.CutPrefix(path.RequestTarget, "/httpbin/")

	resp, err := http.Get("https://httpbin.org/" + rest)
	if err != nil {
		log.Fatalf("GET error: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		log.Fatalf("Status error: %v", resp.StatusCode)
	}

	w.WriteStatusLine((response.StatusCode(resp.StatusCode)))
	headers := response.GetDefaultHeaders(0)
	for k, values := range resp.Header {
		if len(values) == 0 {
			continue
		}
		headers.Set(k, values[0])
	}
	headers.Del("Content-Length")
	headers.Set("Transfer-Encoding", "chunked")

	// Trailer
	headers.Set("Trailer", "X-Content-SHA256, X-Content-Length")

	w.WriteHeaders(headers)

	buf := make([]byte, 1024)
	hasher := sha256.New()

	size := 0

	for {
		n, err := resp.Body.Read(buf)
		if n > 0 {
			hasher.Write(buf[:n])
			if _, writeErr := w.WriteChunkedBody(buf[:n]); writeErr != nil {
				return
			}
			size += n
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			// handle error
			return
		}
	}

	_, _ = w.WriteChunkedBodyDone()
	sum := hasher.Sum(nil)

	w.WriteTrailers(sum, size)
}

func getMessageBody(path string) string {
	if path == "/yourproblem" {
		return `<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`
	} else if path == "/myproblem" {
		return `<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`
	} else {
		return `<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`
	}
}
