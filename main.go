package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

const inputFilePath = "messages.txt"

func main() {
	// Open
	f, err := os.Open(inputFilePath)
	if err != nil {
		log.Fatal(err)
	}

	lines := getLinesChannel(f)
	for line := range lines {
		fmt.Printf("read: %s\n", line)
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
