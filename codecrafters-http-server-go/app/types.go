package main

import (
	"context"
	"fmt"
	"net"
	"strings"
)

type Method int

const (
	GET Method = iota
	POST
	PUT
	DELETE
)

// Function to convert a string back to an enum
func ParseMethod(s string) (Method, error) {
	// We can convert the input string to uppercase for case-insensitive matching
	switch strings.ToUpper(s) {
	case "GET":
		return GET, nil
	case "POST":
		return POST, nil
	case "PUT":
		return PUT, nil
	case "DELETE":
		return DELETE, nil
	default:
		return -1, fmt.Errorf("unknown method: %s", s)
	}
}

func (m Method) String() string {
	switch m {
	case GET:
		return "GET"
	case POST:
		return "POST"
	case PUT:
		return "PUT"
	case DELETE:
		return "DELETE"
	default:
		return "UNKNOWN"
	}
}

type Request struct {
	method      Method
	path        string
	version     string
	headers     map[string]string
	path_params map[string]string
	body        string
}

type Command func(context.Context, Request, *net.Conn) *Response

type Route struct {
	method     Method
	path       string
	path_regex string
	handler    Command
}

type StatusMessage int

const (
	OK StatusMessage = iota
	CREATED
	NOT_FOUND
	INTERNAL_SERVER_ERROR
)

func (s StatusMessage) String() string {
	switch s {
	case OK:
		return "OK"
	case CREATED:
		return "Created"
	case NOT_FOUND:
		return "Not Found"
	case INTERNAL_SERVER_ERROR:
		return "Internal Server Error"
	default:
		return ""
	}
}

func (s StatusMessage) code() string {
	switch s {
	case OK:
		return "200"
	case CREATED:
		return "201"
	case NOT_FOUND:
		return "404"
	case INTERNAL_SERVER_ERROR:
		return "500"
	default:
		return ""
	}
}

type Response struct {
	conn           net.Conn
	content_type   string
	content_length string
	body           string
	status_message StatusMessage
}
