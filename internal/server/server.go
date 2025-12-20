package server

import (
	"fmt"
	"log"
	"net"
	"sync/atomic"
	"tcp2http/internal/response"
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
	err := response.WriteStatusLine(conn, response.StatusOK)
	if err != nil {
		fmt.Printf("Error writing the Status Line: %v\n", err)
		return err
	}

	h := response.GetDefaultHeaders(0)

	err = response.WriteHeaders(conn, h)
	if err != nil {
		fmt.Printf("Error writing headers: %v\n", err)
		return err
	}

	return nil
}
