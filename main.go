package main

import (
	"fmt"
	"io"
	"log"
	"os"
)

func main() {

	// Open
	f, err := os.Open("./messages.txt")
	if err != nil {
		log.Fatal(err)
	}
	
	defer f.Close()

	for {
		// Read
		buf := make([]byte, 8)
		bytes, err := f.Read(buf)

		// Print
		fmt.Printf("read: %s\n", string(buf[:bytes]))

		if err != nil {
			if err == io.EOF {				
				break
			}
			// Handle any other non-EOF error
			log.Fatal(err)
		}		
	}
}
