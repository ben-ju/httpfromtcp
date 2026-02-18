package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"httpfromtcp/internal/headers"
	"httpfromtcp/internal/request"
	"httpfromtcp/internal/response"
	"httpfromtcp/internal/server"
	"io"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func handler(w *response.Writer, r *request.Request) *server.HandlerError {
	var body []byte
	var statusCode response.StatusCode

	switch r.RequestLine.RequestTarget {
	case "/yourproblem":
		statusCode = response.BAD_REQUEST
		body = []byte(`<html>
  <head>
    <title>400 Bad Request</title>
  </head>
  <body>
    <h1>Bad Request</h1>
    <p>Your request honestly kinda sucked.</p>
  </body>
</html>`)

	case "/myproblem":
		statusCode = response.INTERNAL_ERROR
		body = []byte(`<html>
  <head>
    <title>500 Internal Server Error</title>
  </head>
  <body>
    <h1>Internal Server Error</h1>
    <p>Okay, you know what? This one is on me.</p>
  </body>
</html>`)

	default:
		statusCode = response.OK
		body = []byte(`<html>
  <head>
    <title>200 OK</title>
  </head>
  <body>
    <h1>Success!</h1>
    <p>Your request was an absolute banger.</p>
  </body>
</html>`)
	}

	if err := w.WriteStatusLine(statusCode); err != nil {
		return &server.HandlerError{
			StatusCode:   response.INTERNAL_ERROR,
			ErrorMessage: err.Error(),
		}
	}

	h := headers.NewHeaders()
	h.Set("Content-Type", "text/html")
	h.Set("Connection", "close")
	h.Set("Content-Length", strconv.Itoa(len(body)))

	if err := w.WriteHeaders(h); err != nil {
		return &server.HandlerError{
			StatusCode:   response.INTERNAL_ERROR,
			ErrorMessage: err.Error(),
		}
	}

	if _, err := w.WriteBody(body); err != nil {
		return &server.HandlerError{
			StatusCode:   response.INTERNAL_ERROR,
			ErrorMessage: err.Error(),
		}
	}

	return nil
}

func proxyHandler(w *response.Writer, r *request.Request) *server.HandlerError {
	if strings.HasPrefix(r.RequestLine.RequestTarget, "/httpbin/") {
		return proxyHandlerHTTPBin(w, r)
	}

	switch r.RequestLine.RequestTarget {
	case "/video":
		return videoHandler(w, r)
	default:
		return &server.HandlerError{
			StatusCode:   response.NOT_FOUND,
			ErrorMessage: "Server doesn't support this route",
		}
	}
}

func videoHandler(w *response.Writer, r *request.Request) *server.HandlerError {
	videoData, err := os.ReadFile("assets/vim.mp4")
	if err != nil {
		return &server.HandlerError{
			StatusCode:   response.INTERNAL_ERROR,
			ErrorMessage: "Could not read video file",
		}
	}

	if err := w.WriteStatusLine(response.OK); err != nil {
		return &server.HandlerError{
			StatusCode:   response.INTERNAL_ERROR,
			ErrorMessage: err.Error(),
		}
	}

	h := headers.NewHeaders()
	h.Set("Content-Type", "video/mp4")
	h.Set("Content-Length", strconv.Itoa(len(videoData)))

	if err := w.WriteHeaders(h); err != nil {
		return &server.HandlerError{
			StatusCode:   response.INTERNAL_ERROR,
			ErrorMessage: err.Error(),
		}
	}

	if _, err := w.WriteBody(videoData); err != nil {
		return &server.HandlerError{
			StatusCode:   response.INTERNAL_ERROR,
			ErrorMessage: err.Error(),
		}
	}

	return nil
}

func proxyHandlerHTTPBin(w *response.Writer, r *request.Request) *server.HandlerError {
	fullURL := "https://httpbin.org" + strings.TrimPrefix(r.RequestLine.RequestTarget, "/httpbin")

	resp, err := http.Get(fullURL)
	if err != nil {
		return &server.HandlerError{
			StatusCode:   response.BAD_GATEWAY,
			ErrorMessage: "Couldn't retrieve the proxy",
		}
	}
	defer resp.Body.Close()

	if err := w.WriteStatusLine(response.OK); err != nil {
		return &server.HandlerError{
			StatusCode:   response.INTERNAL_ERROR,
			ErrorMessage: err.Error(),
		}
	}

	h := headers.NewHeaders()
	h.Set("Content-Type", "application/json")
	h.Set("Connection", "keep-alive")
	h.Set("Transfer-Encoding", "chunked")
	h.Set("Trailer", "X-Content-SHA256, X-Content-Length")
	resp.Header.Del("Content-Length")

	if err := w.WriteHeaders(h); err != nil {
		return &server.HandlerError{
			StatusCode:   response.INTERNAL_ERROR,
			ErrorMessage: err.Error(),
		}
	}

	buf := make([]byte, 4096)
	var fullBody []byte

	for {
		n, err := resp.Body.Read(buf)
		if err != nil {
			if errors.Is(err, io.EOF) {
				if _, err := w.WriteChunkedBodyDone(); err != nil {
					log.Printf("Error writing final chunk: %v", err)
				}

				hash := sha256.Sum256(fullBody)
				hashStr := hex.EncodeToString(hash[:])

				trailers := headers.NewHeaders()
				trailers.Set("X-Content-SHA256", hashStr)
				trailers.Set("X-Content-Length", strconv.Itoa(len(fullBody)))

				if err := w.WriteTrailers(trailers); err != nil {
					log.Printf("Error writing trailers: %v", err)
				}

				if _, err := w.WriteTrailersTerminator(); err != nil {
					log.Printf("Error writing trailers terminator: %v", err)
				}

				break
			}
			return &server.HandlerError{
				StatusCode:   response.INTERNAL_ERROR,
				ErrorMessage: "Error reading proxy response",
			}
		}

		fullBody = append(fullBody, buf[:n]...)

		if _, err := w.WriteChunkedBody(buf[:n]); err != nil {
			log.Printf("Error writing chunk: %v", err)
			return &server.HandlerError{
				StatusCode:   response.INTERNAL_ERROR,
				ErrorMessage: "Error streaming response",
			}
		}
	}

	return nil
}
