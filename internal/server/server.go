package server

import (
	"errors"
	"httpfromtcp/internal/headers"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"log"
	"net"
	"strconv"
	"sync/atomic"
	"time"
)

type Server struct {
	Address  string
	Port     int
	Listener net.Listener
	handler  Handler
	closed   atomic.Bool
}

type HandlerError struct {
	StatusCode   response.StatusCode
	ErrorMessage string
}

type Handler func(w *response.Writer, r *request.Request) *HandlerError

const HOST = "localhost"

func Serve(port int, handler Handler) (*Server, error) {
	serverAddress := net.JoinHostPort(HOST, strconv.Itoa(port))
	listener, err := net.Listen("tcp", serverAddress)
	if err != nil {
		return nil, errors.New("Couldn't start the server")
	}
	server := &Server{
		Address:  serverAddress,
		Port:     port,
		Listener: listener,
		handler:  handler,
	}
	go server.listen()

	return server, nil
}

func (s *Server) Close() error {
	s.closed.Store(true)
	err := s.Listener.Close()
	if err != nil {
		return err
	}
	return nil
}

func (s *Server) listen() {
	for {
		conn, err := s.Listener.Accept()
		if err != nil {
			if s.closed.Load() {
				return
			}
			log.Printf("Error: %v", err)
			continue
		}
		go s.handle(conn)
	}
}

func (s *Server) handle(conn net.Conn) {
	defer conn.Close()

	// Set timeouts to prevent hanging connections
	conn.SetReadDeadline(time.Now().Add(30 * time.Second))
	conn.SetWriteDeadline(time.Now().Add(30 * time.Second))

	w := response.NewWriter(conn)
	req, err := request.RequestFromReader(conn)
	if err != nil {
		hErr := &HandlerError{
			StatusCode:   response.CLIENT_ERROR,
			ErrorMessage: err.Error(),
		}
		hErr.Write(w)
		return
	}
	hErr := s.handler(w, req)
	if hErr != nil {
		hErr.Write(w)
		return
	}
}

func (err *HandlerError) Error() string {
	return err.ErrorMessage
}
func (he HandlerError) Write(w *response.Writer) {
	if err := w.WriteStatusLine(he.StatusCode); err != nil {
		log.Printf("Error writing status line: %v", err)
		return
	}
	messageBytes := []byte(he.ErrorMessage)
	h := headers.NewHeaders()
	h.Set("Content-Length", strconv.Itoa(len(messageBytes)))
	h.Set("Connection", "close")
	h.Set("Content-Type", "text/plain")
	if err := w.WriteHeaders(h); err != nil {
		log.Printf("Error writing headers: %v", err)
		return
	}
	if _, err := w.WriteBody(messageBytes); err != nil {
		log.Printf("Error writing body: %v", err)
	}
}
