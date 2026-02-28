package request

import (
	"fmt"
	"io"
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

func RequestFromReader(reader io.Reader) (*Request, error) {
	b, err := io.ReadAll(reader)
	if err != nil {
		fmt.Println(err)
		return nil, err
	}

	rl, err := parseRequestLine(string(b))
	if err != nil {
		return nil, fmt.Errorf("error: %v", err)
	}

	return &Request{
		RequestLine: *rl,
	}, nil
}

func parseRequestLine(s string) (*RequestLine, error) {
	parts := strings.Split(s, "\r\n")
	if len(parts) < 1 {
		return nil, fmt.Errorf("Empty request")
	}
	requestLine := parts[0]
	rlParts := strings.Split(requestLine, " ")
	if len(rlParts) < 3 {
		return nil, fmt.Errorf("incomplete request-line")
	}

	method := rlParts[0]
	path := rlParts[1]
	httpVersion := rlParts[2]

	for _, char := range method {
		if char < 'A' || char > 'Z' {
			return nil, fmt.Errorf("method should be uppercase")
		}
	}

	if httpVersion != "HTTP/1.1" {
		return nil, fmt.Errorf("got version -> %s. want -> 1.1", httpVersion)
	}
	httpVersion = "1.1"

	return &RequestLine{
		HttpVersion:   httpVersion,
		RequestTarget: path,
		Method:        method,
	}, nil

}
