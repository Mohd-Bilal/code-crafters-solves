package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"regexp"
)

// Ensures gofmt doesn't remove the "net" and "os" imports above (feel free to remove this!)
var _ = net.Listen
var _ = os.Exit

func main() {
	// You can use print statements as follows for debugging, they'll be visible when running tests.
	fmt.Println("Logs from your program will appear here!")
	directory_flag := flag.String("directory", "/tmp", "A file directory with files")
	flag.Parse()

	ctx := context.Background()
	ctx = context.WithValue(ctx, "directory", *directory_flag)

	l, err := net.Listen("tcp", "0.0.0.0:4221")
	if err != nil {
		fmt.Println("Failed to bind to port 4221")
		os.Exit(1)
	}

	allowed_path_param := "[A-Za-z0-9-._~]+"

	routes := make([]Route, 0)
	routes = append(routes, Route{
		method:  GET,
		path:    "/echo/{value}",
		handler: handleEcho,
	})

	routes = append(routes, Route{
		method:  GET,
		path:    "/",
		handler: handleOK,
	})

	routes = append(routes, Route{
		method:  GET,
		path:    "/user-agent",
		handler: handleUserAgent,
	})

	routes = append(routes, Route{
		method:  GET,
		path:    "/files/{file_path}",
		handler: handleFile,
	})

	routes = append(routes, Route{
		method:  POST,
		path:    "/files/{file_path}",
		handler: handleFileCreate,
	})

	re := regexp.MustCompile("{(" + allowed_path_param + ")}")
	for i := range routes {
		routes[i].path_regex = re.ReplaceAllString(routes[i].path, "(?P<$1>"+allowed_path_param+")") + "$"
	}

	for {

		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			os.Exit(1)
		}

		go func(conn net.Conn) {
			defer conn.Close()
			close_connection := false
			for close_connection == false {
				request, eof := ParseRequest(conn)
                        if eof {
                                break
                        }
				log.Println("Handling request: ", request)
				match_found := false
				for _, route := range routes {
					if route.method != request.method {
						continue
					}
					x := regexp.MustCompile(route.path_regex)
					if match := x.FindStringSubmatch(request.path); match != nil {
						match_found = true
						// 3. Get the names of the subexpressions
						names := x.SubexpNames()
						// 4. Build the map
						path_params := make(map[string]string)
						for i, name := range names {
							// The first index (i=0) is the full match, which has an empty name
							if i != 0 && name != "" {
								path_params[name] = match[i]
							}
						}
						request.path_params = path_params
						response := route.handler(ctx, request, &conn)
						handleResponse(request, *response)
					}
				}
				if !match_found {
					response := handleNotFound(ctx, request, &conn)
					handleResponse(request, *response)
				}
				if request.headers["Connection"] == "close" {
					close_connection = true
				}
			}
		}(conn)
	}

}
