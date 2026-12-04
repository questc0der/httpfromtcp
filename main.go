package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		log.Fatalf("could not open the messages.txt: %s\n", err)
	}
	defer file.Close()

	var currentLine string

	for {

		data := make([]byte, 8)
		_, err := file.Read(data)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			log.Fatalf("Error while reading: %s\n", err.Error())
		}

		if i := bytes.IndexByte(data, '\n'); i != -1 {
			currentLine += string(data[:i])
			data = data[i+1:]
			fmt.Printf("read: %s\n", currentLine)
			currentLine = ""
		}
		currentLine += string(data)
	}
	fmt.Printf("read: %s\n", currentLine)
}
