package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	add, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		log.Fatal(err)
	}

	conn, err := net.DialUDP("udp", nil, add)
	if err != nil {
		log.Fatal(err)
	}

	rdr := bufio.NewReader(os.Stdin)

	for {
		fmt.Println(">")
		line, err := rdr.ReadString('\n')
		if err != nil {
			fmt.Println(err)
		}
		_, err = conn.Write([]byte(line))
		if err != nil {
			fmt.Println(err)
		}
	}

}
