package main

import (
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

func main() {

	// Open
	f, err := os.Open("./messages.txt")
	if err != nil {
		log.Fatal(err)
	}
	
	defer f.Close()

	var currentLine string

	for {
		// Read
		buf := make([]byte, 8)
		bytes, err := f.Read(buf)

		currentLine += string(buf[:bytes])
		parts := strings.Split(currentLine, "\n")
		
		for _, p := range parts[:len(parts)-1] {
			fmt.Printf("read: %s\n", p)
		}

		// Keep the last partial line (if any) for the next read
		currentLine = parts[len(parts)-1]			

		if err != nil {
			if err == io.EOF {			
				// Print any remaining partial line
				if len(currentLine) > 0 {
					fmt.Printf("read: %s\n", currentLine)
				}
				// End of file reached	
				break
			}
			// Handle any other non-EOF error
			log.Fatal(err)
		}		
	}
}
