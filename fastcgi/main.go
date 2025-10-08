package main

import (
    "fmt"
    "net"
    "net/http"
    "net/http/fcgi"
    "os"
)

func handler(w http.ResponseWriter, r *http.Request) {
    fmt.Fprintf(w, "Hello from FastCGI! PID: %d\n", os.Getpid())
}

func main() {
    listener, err := net.Listen("tcp", ":9000")
    if err != nil {
        panic(fmt.Sprintf("Failed to listen on :9000: %v", err))
    }

    if err := fcgi.Serve(listener, http.HandlerFunc(handler)); err != nil {
        panic(err)
    }
}