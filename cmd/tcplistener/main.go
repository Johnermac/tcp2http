package main

import (
	"fmt"
	"log"
	"net"
	"tcp2http/internal/request"
)

const port = ":42069"

func main() {

	listener, err := net.Listen("tcp", port)
	if err != nil {
		log.Fatal(err)
	}

	defer listener.Close() // print message when closed

	fmt.Println("Listening on", port)

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Fatal(err)
		}

		//fmt.Println("A connection has been accepted!")
		req, err := request.RequestFromReader(conn)
		if err != nil {
			fmt.Println("Error parsing request:", err)
		} else {
			fmt.Printf("Request line:\n - Method: %s\n - Target: %s\n - Version: %s\n",
				req.RequestLine.Method,
				req.RequestLine.RequestTarget,
				req.RequestLine.HttpVersion)
			fmt.Println("Headers:")
			for k, v := range req.Headers {
				fmt.Printf(" - %s: %s\n", k, v)
			}
			fmt.Println("Body:", string(req.Body))
		}

		conn.Close()
		//fmt.Println("Connection to ", conn.RemoteAddr(), "closed")

	}
}
