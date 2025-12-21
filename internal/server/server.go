package server

import (
	"fmt"
	"net"
	"sync/atomic"
	"tcp2http/internal/request"
	"tcp2http/internal/response"
)

type Server struct {
	State    atomic.Bool
	listener net.Listener
	handler  Handler
}

type Handler func(w *response.Writer, req *request.Request)

const bufferSize = 8

func Serve(port int, h Handler) (*Server, error) {

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		return nil, err
	}

	s := &Server{
		listener: l,
		handler:  h,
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

func (s *Server) handle(conn net.Conn) {
	w := response.NewWriter(conn)
	defer conn.Close()

	r, err := request.RequestFromReader(conn)
	if err != nil {
		body := []byte(fmt.Sprintf("Error parsing request: %v", err))
		response.HandlerHelperResponse(w, response.StatusBadRequest, body)
		return
	}

	s.handler(w, r)
}
