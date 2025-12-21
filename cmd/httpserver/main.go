package main

import (
	"log"
	"os"
	"os/signal"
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

	switch path {
	case "/yourproblem":
		response.HandlerHelperResponse(w, response.StatusBadRequest, body)
	case "/myproblem":
		response.HandlerHelperResponse(w, response.StatusInternalServerError, body)
	default:
		response.HandlerHelperResponse(w, response.StatusOK, body)
	}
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
