package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

func main() {
	fmt.Println("Starting HTTP server on port 8080...")
	
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Printf("Error starting server: %v\n", err)
		return
	}
	defer listener.Close()

	fmt.Println("Server listening on http://localhost:8080")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Printf("Error accepting connection: %v\n", err)
			continue
		}
		
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()
	
	reader := bufio.NewReader(conn)
	
	// Read the first line of the HTTP request
	requestLine, _, err := reader.ReadLine()
	if err != nil {
		fmt.Printf("Error reading request: %v\n", err)
		return
	}
	
	// Parse HTTP method, path, and version
	parts := strings.Split(string(requestLine), " ")
	if len(parts) < 3 {
		sendResponse(conn, "400 Bad Request", "text/plain", "Bad Request")
		return
	}
	
	method := parts[0]
	path := parts[1]
	
	fmt.Printf("Request: %s %s\n", method, path)
	
	// Read headers (skip for basic implementation)
	for {
		line, _, err := reader.ReadLine()
		if err != nil || len(line) == 0 {
			break
		}
	}
	
	// Simple routing
	switch path {
	case "/":
		sendResponse(conn, "200 OK", "text/html", "<h1>Welcome to Go HTTP Server!</h1><p>Built without external dependencies</p>")
	case "/hello":
		sendResponse(conn, "200 OK", "text/plain", "Hello, World!")
	case "/json":
		sendResponse(conn, "200 OK", "application/json", `{"message": "Hello from Go!", "server": "custom"}`)
	default:
		sendResponse(conn, "404 Not Found", "text/html", "<h1>404 - Page Not Found</h1>")
	}
}

func sendResponse(conn net.Conn, status string, contentType string, body string) {
	response := fmt.Sprintf(
		"HTTP/1.1 %s\r\n"+
			"Content-Type: %s\r\n"+
			"Content-Length: %d\r\n"+
			"Connection: close\r\n"+
			"\r\n"+
			"%s",
		status, contentType, len(body), body)
	
	conn.Write([]byte(response))
}