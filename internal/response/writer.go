package response

import (
	"errors"
	"httpfromtcp/internal/headers"
	"io"
)

type Writer struct {
	conn        io.Writer
	writerState WriterState
}

func NewWriter(conn io.Writer) *Writer {
	return &Writer{
		writerState: WRITER_STATE_STATUS_LINE,
		conn:        conn,
	}
}

func (w *Writer) WriteStatusLine(statusCode StatusCode) error {
	if w.writerState != WRITER_STATE_STATUS_LINE {
		return errors.New("Error writing status line")
	}
	var err error
	defer func() {
		w.writerState = WRITER_STATE_HEADERS
	}()

	switch statusCode {
	case OK:
		_, err = w.conn.Write([]byte("HTTP/1.1 200 OK\r\n"))
	case CREATED:
		_, err = w.conn.Write([]byte("HTTP/1.1 201 Created\r\n"))
	case NO_CONTENT:
		_, err = w.conn.Write([]byte("HTTP/1.1 204 No Content\r\n"))
	case BAD_REQUEST:
		_, err = w.conn.Write([]byte("HTTP/1.1 400 Bad Request\r\n"))
	case NOT_FOUND:
		_, err = w.conn.Write([]byte("HTTP/1.1 404 Not Found\r\n"))
	case METHOD_NOT_ALLOWED:
		_, err = w.conn.Write([]byte("HTTP/1.1 405 Method Not Allowed\r\n"))
	case INTERNAL_ERROR:
		_, err = w.conn.Write([]byte("HTTP/1.1 500 Internal Server Error\r\n"))
	case NOT_IMPLEMENTED:
		_, err = w.conn.Write([]byte("HTTP/1.1 501 Not Implemented\r\n"))
	case BAD_GATEWAY:
		_, err = w.conn.Write([]byte("HTTP/1.1 502 Bad Gateway\r\n"))
	case SERVICE_UNAVAILABLE:
		_, err = w.conn.Write([]byte("HTTP/1.1 503 Service Unavailable\r\n"))
	default:
		return errors.New("unknown status code")
	}
	if err != nil {
		return err
	}
	return nil
}

func (w *Writer) WriteHeaders(h headers.Headers) error {
	if w.writerState != WRITER_STATE_HEADERS {
		return errors.New("couldn't write to headers")
	}
	defer func() {
		w.writerState = WRITER_STATE_BODY
	}()
	for k, v := range h {
		formattedHeader := []byte(k + ": " + v + "\r\n")
		_, err := w.conn.Write(formattedHeader)
		if err != nil {
			return err
		}
	}
	_, err := w.conn.Write([]byte("\r\n"))
	if err != nil {
		return err
	}
	return nil
}

func (w *Writer) WriteBody(p []byte) (int, error) {
	if w.writerState != WRITER_STATE_BODY {
		return 0, errors.New("couldn't write body")
	}
	n, err := w.conn.Write(p)
	if err != nil {
		return 0, err
	}
	return n, nil
}

func (w *Writer) WriteTrailers(h headers.Headers) error {
	if w.writerState != WRITER_STATE_TRAILERS {
		return errors.New("couldn't write trailers")
	}
	for k, v := range h {
		formattedHeader := []byte(k + ": " + v + "\r\n")
		_, err := w.conn.Write(formattedHeader)
		if err != nil {
			return err
		}
	}
	return nil
}
