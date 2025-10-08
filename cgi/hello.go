package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Printf("Hello from CGI! PID: %d\n", os.Getpid())
}
