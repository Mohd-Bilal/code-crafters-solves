package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"path"
)

func handleEcho(ctx context.Context, request Request, conn *net.Conn) *Response {

	fmt.Println("Handle echo")
	path_param := request.path_params["value"]

	response := Response{
		conn:           *conn,
		content_type:   "text/plain",
		body:           path_param,
		status_message: OK,
	}

	return &response

}

func handleNotFound(ctx context.Context, request Request, conn *net.Conn) *Response {
	fmt.Println("Handle not found")
	return &Response{
		conn:           *conn,
		status_message: NOT_FOUND,
	}
}

func handleOK(ctx context.Context, request Request, conn *net.Conn) *Response {
	fmt.Println("Handle ok")

	response := Response{
		conn:           *conn,
		status_message: OK,
	}
	return &response

}

func handleUserAgent(ctx context.Context, request Request, conn *net.Conn) *Response {

	fmt.Println("Handle user agent")
	user_agent := request.headers["User-Agent"]

	response := Response{
		conn:           *conn,
		content_type:   "text/plain",
		body:           user_agent,
		status_message: OK,
	}

	return &response

}

func handleFile(ctx context.Context, request Request, conn *net.Conn) *Response {
	file_path := request.path_params["file_path"]
	file_path = path.Join(ctx.Value("directory").(string), file_path)
	fmt.Println("File path: ", file_path)
	data, err := os.ReadFile(file_path)
	response := Response{}
	if err != nil {
		response = Response{
			conn:           *conn,
			status_message: NOT_FOUND,
		}
	} else {
		// Convert the byte slice to a string and print it.
		response = Response{
			conn:           *conn,
			content_type:   "application/octet-stream",
			body:           string(data),
			status_message: OK,
		}
	}

	return &response
}

func handleFileCreate(ctx context.Context, request Request, conn *net.Conn) *Response {
	file_path := request.path_params["file_path"]
	file_path = path.Join(ctx.Value("directory").(string), file_path)
	fmt.Println("Body length: ", len(request.body))
	err := os.WriteFile(file_path, []byte(request.body), 0644)
	response := Response{}
	if err != nil {
		response = Response{
			status_message: INTERNAL_SERVER_ERROR,
		}

	} else {
		response = Response{
			conn:           *conn,
			status_message: CREATED,
		}
	}

	return &response
}
