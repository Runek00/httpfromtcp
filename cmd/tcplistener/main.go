package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
	"strings"
)

func main() {
	l, err := net.Listen("tcp", "127.0.0.1:42069")
	if err != nil {
		fmt.Printf("%s", err.Error())
		return
	}
	for true {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println(err.Error())
			return
		}
		if conn == nil {
			continue
		}
		fmt.Println("connection accepted")
		for line := range getLinesChannel(conn) {
			fmt.Printf("%s\r\n", line)
		}
		fmt.Println("connection has been closed")
	}
}

func getLinesChannel(f io.ReadCloser) <-chan string {
	out := make(chan string)
	go readLoop(f, out)
	return out
}

func readLoop(f io.ReadCloser, out chan string) {
	readBytes := make([]byte, 8)
	var currentLine strings.Builder
	n, err := f.Read(readBytes)
	for err == nil && n > 0 {
		lines := bytes.Split(readBytes, []byte("\n"))
		currentLine.Write(lines[0])
		for i := 1; i < len(lines); i++ {
			out <- currentLine.String()
			currentLine.Reset()
			currentLine.Write(lines[i])
		}
		readBytes = make([]byte, 8)
		n, err = f.Read(readBytes)
	}
	out <- currentLine.String()
	close(out)
	f.Close()
}
