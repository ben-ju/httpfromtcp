package main

import (
	"fmt"
	"httpfromtcp/internal/request"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println("Error creating the listener to port 42069")
		return
	}
	defer listener.Close()
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error establishing connection with the client")
			break
		}
		// fmt.Println("Accepted connection from", conn.RemoteAddr())

		request, err := request.RequestFromReader(conn)
		if err != nil {
		return
		}
		// fmt.Printf("Request line:\r\n- Method: %v\r\n- Target: %v\r\n- Version: %v\r\n", request.RequestLine.Method,
		// request.RequestLine.RequestTarget, request.RequestLine.HttpVersion)
		fmt.Println("Request line:")
		fmt.Printf("- Method: %v\r\n", request.RequestLine.Method)
		fmt.Printf("- Target: %v\r\n", request.RequestLine.RequestTarget)
		fmt.Printf("- Version: %v\r\n", request.RequestLine.HttpVersion)
		fmt.Println("Headers:")
		for k, v := range request.Headers {
			fmt.Printf("- %v: %v\r\n", k, v)
		}
		fmt.Printf("Body:\r\n%v\r\n", string(request.Body))
		// fmt.Println("connection closed")
	}
}

// func getLinesChannel(f io.ReadCloser) <-chan string {

// 	lines := make(chan string)
// 	go func() {
// 		defer f.Close()
// 		defer close(lines)
// 		currentLineContents := ""
// 		for {
// 			b := make([]byte, 8, 8)
// 			n, err := f.Read(b)
// 			if err != nil {
// 				if currentLineContents != "" {
// 					lines <- currentLineContents
// 				}
// 				if errors.Is(err, io.EOF) {
// 					break
// 				}
// 				fmt.Printf("error: %s\n", err.Error())
// 				return
// 			}
// 			str := string(b[:n])
// 			parts := strings.Split(str, "\n")
// 			for i := 0; i < len(parts)-1; i++ {
// 				lines <- fmt.Sprintf("%s%s", currentLineContents, parts[i])
// 				currentLineContents = ""
// 			}
// 			currentLineContents += parts[len(parts)-1]
// 		}
// 	}()
// 	return lines
// }

