package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
)

func getLinesChannel(f io.ReadCloser) <-chan string {
	str := make(chan string)

	go func() {
		defer f.Close()
		defer close(str)
		var currentLine string

		for {
			data := make([]byte, 8)
			_, err := f.Read(data)
			if err != nil {
				if errors.Is(err, io.EOF) {
					break
				}
				log.Fatalf("Error while reading: %s\n", err.Error())
			}

			if i := bytes.IndexByte(data, '\n'); i != -1 {
				currentLine += string(data[:i])
				data = data[i+1:]
				str <- currentLine
				currentLine = ""
			}
			currentLine += string(data)
		}
		// str <- currentLine
	}()
	return str
}

func main() {
	ln, err := net.Listen("tcp", ":42069")
	if err != nil {
		log.Fatal(err)
	}
	defer ln.Close()

	for {
		conn, err := ln.Accept()

		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("Connection accpeted from", conn.RemoteAddr())

		line := getLinesChannel(conn)

		for i := range line {
			fmt.Printf("read: %s\n", i)
		}
		fmt.Println("Connection to ", conn.RemoteAddr(), "closed")
	}
}
