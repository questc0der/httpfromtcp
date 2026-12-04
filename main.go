package main

import (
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

	for {
		data := make([]byte, 8)
		_, err = file.Read(data)
		if err == io.EOF {
			break
		}
		fmt.Fprintf(os.Stdout, "read: %s\n", data)

	}

}
