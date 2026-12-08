package request

import (
	"errors"
	"io"
	"log"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

//GET / HTTP/1.1\r\nHost: localhost:42069\r\nUser-Agent: curl/7.81.0\r\nAccept: */*\r\n\r\n

func RequestFromReader(reader io.Reader) (*Request, error) {
	read, err := io.ReadAll(reader)
	if err != nil {
		log.Fatal(err)
	}

	var r Request

	requestLine := strings.Split(string(read), "\r\n")
	getMethod := strings.Split(requestLine[0], "HTTP/")
	split := strings.Split(getMethod[0], " ")
	if split[0] == "" {
		return &Request{}, errors.New("No Method Provided")
	}
	r.RequestLine.Method = split[0]
	if split[1] == "" {
		return &Request{}, errors.New("No target provided to request to")
	}
	r.RequestLine.RequestTarget = split[1]
	if getMethod[1] == "" {
		return &Request{}, errors.New("HTTP version not found")
	}
	r.RequestLine.HttpVersion = strings.TrimSpace(getMethod[1])

	return &r, nil
}
