package server

import (
	"bytes"
	"fmt"
	"io"
	"log"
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

type Handler func(w io.Writer, req *request.Request) *HandlerError

type HandlerError struct {
	StatusCode response.StatusCode
	Message    string
}

const bufferSize = 8

func Serve(port int, h Handler) (*Server, error) {

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err != nil {
		log.Fatal(err)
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

func (s *Server) handle(conn net.Conn) error {
	defer conn.Close()

	r, err := request.RequestFromReader(conn)

	if err != nil {
		return err
	}

	buf := &bytes.Buffer{}

	he := s.handler(buf, r)

	if he != nil {
		writeError(conn, he)
	} else {
		writeSuccess(conn, buf, response.StatusOK)
	}

	return nil
}

func writeError(w io.Writer, he *HandlerError) error {
	err := response.WriteStatusLine(w, he.StatusCode)
	if err != nil {
		return err
	}

	h := response.GetDefaultHeaders(len(he.Message))

	err = response.WriteHeaders(w, h)
	if err != nil {
		return err
	}

	_, err = fmt.Fprintf(w, he.Message)

	return err
}

func writeSuccess(w io.Writer, b *bytes.Buffer, r response.StatusCode) error {
	err := response.WriteStatusLine(w, r)
	if err != nil {
		return err
	}

	h := response.GetDefaultHeaders(b.Len())

	err = response.WriteHeaders(w, h)
	if err != nil {
		return err
	}

	_, err = b.WriteTo(w)

	return err
}
