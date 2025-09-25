package main

import (
	"fmt"
	"io"
	"net"
	"strings"
)

func main() {

	//file, err := os.Open("messages.txt")

	ln, err := net.Listen("tcp", ":42069")
	defer ln.Close()

	if err != nil {
		fmt.Println("Couldn't open tcp")
	}

	for {
		conn, err := ln.Accept()
		if err != nil {
			fmt.Println("Couldn't accept the connection", err)
			return
		}
		fmt.Println("connection accepted at port 42069 successfully")

		go getLinesChannel(conn)
	}

}

func getLinesChannel(f io.ReadCloser) <-chan string {

	ch := make(chan string)
	go func() {
		defer close(ch)
		defer f.Close()

		buffer := make([]byte, 8)
		currentLine := ""

		for {
			n, err := f.Read(buffer)

			if n > 0 {
				chunk := (string(buffer[:n]))
				parts := strings.Split(chunk, "\n")

				currentLine += parts[0]

				for i := 1; i < len(parts); i++ {

					//out_part := strings.TrimSpace(part)
					//fmt.Printf("%s\n", currentLine)
					ch <- currentLine
					currentLine = parts[i]

				}

			}

			if err == io.EOF {
				break
			}

			if err != nil {
				fmt.Println("File read error: ", err)
				break
			}

		}

		if currentLine != "" {
			ch <- currentLine
		}

	}()

	return ch
}
