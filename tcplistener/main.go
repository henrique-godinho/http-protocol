package main

import (
	"fmt"
	"http-protocol/internal/request"
	"log"
	"net"
)

func main() {
	l, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal(err)
	}
	defer l.Close()

	for {
		conn, err := l.Accept()
		if err != nil {
			log.Fatal(err)
			return
		}
		fmt.Println("connection accepted")

		requestLine, err := request.RequestFromReader(conn)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("Request line:\n- Method: %s\n- Target: %s\n- Version: %s\n", requestLine.RequestLine.Method, requestLine.RequestLine.RequestTarget, requestLine.RequestLine.HttpVersion)

		headers := requestLine.Headers

		fmt.Println("Headers:")

		for key := range headers {
			fmt.Printf("- %s: %s\n", key, headers[key])
		}
		fmt.Println()
		fmt.Println("connection closed")

		fmt.Printf("Body:\n %s", string(requestLine.Body))

	}

}

// func getLinesChannel(conn net.Conn) <-chan string {
// 	ch := make(chan string)
// 	var current_line string

// 	go func() {
// 		defer close(ch)
// 		defer conn.Close()
// 		buffer := make([]byte, 8)
// 		for {
// 			n, err := conn.Read(buffer)
// 			if err != nil {
// 				if current_line != "" {
// 					ch <- current_line
// 				}
// 				if err == io.EOF {
// 					break
// 				}
// 				fmt.Println(err)
// 				return
// 			}
// 			parts := strings.Split(string(buffer[:n]), "\n")

// 			for i := 0; i < len(parts)-1; i++ {
// 				ch <- current_line + parts[i]
// 				current_line = ""
// 			}
// 			current_line = current_line + parts[len(parts)-1]
// 		}
// 	}()

// 	return ch
// }
