package main

import (
	"fmt"
	"io"
	"log"
	"net"
	"strings"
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

		fmt.Println("A connection has been accepted!")

		lines := getLinesChannel(conn)
		for line := range lines {
			fmt.Println("read: ", line)
		}
		conn.Close()
		fmt.Println("Connection to ", conn.RemoteAddr(), "closed")

	}

}

func getLinesChannel(f io.ReadCloser) <-chan string {

	ch := make(chan string)
	var currentLine string

	go func() {
		defer close(ch)
		defer f.Close()

		for {

			// Read
			buf := make([]byte, 8)
			bytes, err := f.Read(buf)

			currentLine += string(buf[:bytes])
			parts := strings.Split(currentLine, "\n")

			for _, p := range parts[:len(parts)-1] {
				ch <- p
			}

			currentLine = parts[len(parts)-1]

			if err != nil {
				if err == io.EOF {
					// Print any remaining partial line
					if len(currentLine) > 0 {
						ch <- currentLine
					}
					// End of file reached
					break
				}
				// Handle any other non-EOF error
				log.Fatal(err)
			}
		}

	}()

	return ch

}
