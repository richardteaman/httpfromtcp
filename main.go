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
		fmt.Println("Couldn't open messages.txt")
	}

	defer file.Close()

	buffer := make([]byte, 8)
	currentLine := ""

	for {
		n, err := file.Read(buffer)
		if n > 0 {
			chunk := (string(buffer[:n]))
			parts := strings.Split(chunk, "\n")

			for i := 0; i < len(parts)-1; i++ {
				line := currentLine + parts[i]
				if len(parts) > 1 {
					fmt.Printf("read %s\n", line)
					currentLine = ""
				}

			}

			currentLine += parts[len(parts)-1]
		}

		if err == io.EOF {
			break
		}

		if err != nil {
			fmt.Println("File read error: ", err)
			break
		}

		if currentLine != "" {
			fmt.Printf("read %s\n", currentLine)
		}

	}

}
