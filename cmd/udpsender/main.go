package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", "localhost:42069")
	if err != nil {
		fmt.Printf("An error occured while trying to resolve the udp addr : %v", err)
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		fmt.Printf("An error occured while trying to connect to the udp addr : %v", err)
	}
	defer conn.Close()
	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println(">")
		line, _, err := reader.ReadLine()
		if err != nil {
			fmt.Printf("Couldn't read the input : %v", err)
		}
		_, err = conn.Write(line)
		if err != nil {
			fmt.Printf("Couldn't read the input : %v", err)
		}
	}

}
