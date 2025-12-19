package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"
)

type Server struct {
	State    atomic.Bool
	listener net.Listener
}

func Serve(port int) (*Server, error) {

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatal(err)
	}

	s := &Server{
		listener: l,
	}

	s.State.Store(true)

	go s.listen()

	return s, nil

}

func (s *Server) Close() error {
	if s.State.Load() {
		s.State.Store(false)
		s.listener.Close()
		return nil
	}
	return fmt.Errorf("server not running")
}

func (s *Server) listen() error {
	for s.State.Load() {
		conn, err := s.listener.Accept()
		if err != nil {
			if !s.State.Load() {
				return nil
			}
			fmt.Printf("Error accepting connection: %v\n", err)
			continue
		}
		go s.handle(conn)
	}
	return nil
}

func (s *Server) handle(conn net.Conn) error {
	defer conn.Close()
	message := []byte("HTTP/1.1 200 OK\r\nContent-Type: text/plain\r\nContent-Length: 13\r\n\r\nHello World!")
	n, err := conn.Write(message)
	if err != nil {
		fmt.Printf("Error writing to connection: %v\n", err)
		return err
	}
	fmt.Printf("Sent %d bytes to the client\n", n)
	return nil
}
