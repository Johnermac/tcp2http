package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"net"
	"os"
)

func main() {

	udpAddr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		panic(err)
	}

	udpConn, err := net.DialUDP("udp", nil, udpAddr)
	if err != nil {
		panic(err)
	}
	defer udpConn.Close()

	fmt.Printf("UDP Client connected to %s\n", udpAddr.String())

	bf := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		line, err := bf.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				fmt.Println("\nUDP Client exiting.")
				break
			}
			// Handle other read errors
			log.Fatal("ReadString error:", err)
		}
		udpConn.Write([]byte(line))

	}

}
