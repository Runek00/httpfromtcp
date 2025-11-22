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
		fmt.Println(err.Error())
		return
	}
	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		fmt.Println(err.Error())
		return
	}
	defer conn.Close()
	reader := bufio.NewReader(os.Stdin)
	for true {
		fmt.Printf(">")
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		conn.Write([]byte(line))
	}
}
