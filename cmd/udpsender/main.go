package main

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"os"
)

func main() {
	ln, err := net.ResolveUDPAddr("udp", ":42069")

	if err != nil {
		log.Fatal(err)
	}

	conn, err := net.DialUDP("udp", nil, ln)

	if err != nil {
		log.Fatal("Connection error: ", err)
	}

	defer conn.Close()

	scanner := bufio.NewReader(os.Stdin)

	for {
		fmt.Print("> ")
		input, err := scanner.ReadString('\n')
		if err != nil {
			log.Fatalf("Reading error %s\n", err.Error())
		}
		_, err = conn.Write([]byte(input))

		if err != nil {
			log.Fatalf("Sending message error: %s\n", err.Error())
		}
	}
}
