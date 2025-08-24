package main

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"strings"
)

func ParseRequest(conn net.Conn) (Request, bool) {
	r := make([]byte, 1024)

	_, err := conn.Read(r)
	if err == io.EOF {
		return Request{}, true
	}

	if err != nil {
		fmt.Println("Error writing to connection: ", err.Error())
		os.Exit(1)
	}

	request := Request{}

	request_str := string(r)
	request_parts := strings.Split(request_str, "\r\n")
	request_line := strings.Split(request_parts[0], " ")

	request.method, _ = ParseMethod(request_line[0])
	request.path = request_line[1]
	request.version = request_line[2]

	request.headers = make(map[string]string)

	i := 1
	for ; len(request_parts[i]) != 0; i++ {
		value := request_parts[i]
		key_value := strings.Split(value, ": ")
		request.headers[key_value[0]] = key_value[1]
	}
	if len(request_parts[i+1:]) == 1 {
		content_length, _ := strconv.Atoi(request.headers["Content-Length"])
		request.body = request_parts[i+1][:content_length]
	}

	return request, false
}

func applyGzip(str string) string {
	// 1. Create a buffer to hold the compressed data
	fmt.Println("Applying gzip")
	var b bytes.Buffer

	// 2. Create a gzip writer on top of the buffer
	gzWriter := gzip.NewWriter(&b)

	// 3. Write the original string to the gzip writer
	_, err := gzWriter.Write([]byte(str))
	if err != nil {
		log.Fatal(err)
	}

	// 4. Close the gzip writer to flush all data
	if err := gzWriter.Close(); err != nil {
		log.Fatal(err)
	}

	// 5. Get the compressed bytes from the buffer
	return b.String()

}

func handleResponse(request Request, response Response) {
	response_strings := []string{}
	response_strings = append(response_strings, request.version+" "+response.status_message.code()+" "+response.status_message.String())
	client_encoding_schemes := strings.Split(request.headers["Accept-Encoding"], ", ")
	for _, clienclient_encoding_scheme := range client_encoding_schemes {
		if clienclient_encoding_scheme == "gzip" {
			response.body = applyGzip(response.body)
			response_strings = append(response_strings, "Content-Encoding: gzip")
		}
	}

	response.content_length = strconv.Itoa(len(response.body))
	response_strings = append(response_strings, "Content-Type: "+response.content_type)
	response_strings = append(response_strings, "Content-Length: "+response.content_length)
	if len(request.headers["Connection"]) != 0 && request.headers["Connection"] == "close" {
		response_strings = append(response_strings, "Connection: close")
	}
	response_strings = append(response_strings, "")
	response_strings = append(response_strings, response.body)

	response_string := strings.Join(response_strings, "\r\n")
	response.conn.Write([]byte(response_string))
}
