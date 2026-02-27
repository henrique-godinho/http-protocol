package main

import (
	"fmt"
	"io"
	"net"
	"strings"
)

func main() {
	l, err := net.Listen("tcp", ":42069")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer l.Close()
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println(err)
			return
		}
		fmt.Println("Connection accepted")
		ch := getLinesChannel(conn)
		for line := range ch {
			fmt.Println(line)
		}

	}

}

func getLinesChannel(f io.ReadCloser) <-chan string {
	ch := make(chan string)
	b := make([]byte, 8)
	currentLine := ""
	go func() {
		for {
			n, err := f.Read(b)
			newBytes := string(b[:n])
			if err != nil {
				if currentLine != "" {
					ch <- currentLine + newBytes
					currentLine = ""
				}
				if err == io.EOF {
					close(ch)
					break
				} else {
					fmt.Println(err)
					break
				}
			}
			parts := strings.Split(newBytes, "\n")
			for i := 0; i < len(parts)-1; i++ {
				ch <- currentLine + parts[i]
				currentLine = ""
			}
			currentLine += parts[len(parts)-1]
		}
	}()
	return ch
}
