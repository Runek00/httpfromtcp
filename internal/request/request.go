package request

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
)

type Request struct {
	RequestLine RequestLine
	Headers     map[string]string
	Body        []byte
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	req, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	streq := string(req)

	reqLine := strings.Split(streq, "\r\n")[0]

	requestLine, err := parseRequestLine(reqLine)

	if err != nil {
		fmt.Println(err.Error())
		return nil, err
	}

	return &Request{RequestLine: requestLine, Headers: make(map[string]string), Body: make([]byte, 0)}, nil
}

func parseRequestLine(reqLine string) (RequestLine, error) {

	parts := strings.Split(reqLine, " ")
	var requestLine RequestLine
	if len(parts) != 3 {
		return requestLine, errors.New("wrong request line: " + reqLine)
	}
	if invalidMethod(parts[0]) {
		return requestLine, errors.New("invalid method: " + parts[0])
	}
	if parts[2] != "HTTP/1.1" {
		return requestLine, errors.New("wrong version: " + parts[2])
	}
	output := RequestLine{
		HttpVersion:   strings.Split(parts[2], "/")[1],
		RequestTarget: parts[1],
		Method:        parts[0]}
	return output, nil
}

func invalidMethod(s string) bool {
	for _, r := range s {
		if !unicode.IsUpper(r) || !unicode.IsLetter(r) {
			return true
		}
	}
	return false
}
