package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer file.Close()
	b := make([]byte, 8)
	currentLine := ""
	for {
		n, err := file.Read(b)
		currentLine += string(b[:n])
		if err != nil {
			if currentLine != "" {
				fmt.Printf("read: %s\n", currentLine)
				currentLine = ""
			}
			if err == io.EOF {
				break
			} else {
				fmt.Println(err)
				break
			}
		}
		parts := strings.Split(currentLine, "\n")
		for i := 0; i < len(parts)-1; i++ {
			fmt.Printf("read: %s\n", parts[i])
		}
		currentLine = parts[len(parts)-1]
	}
}
