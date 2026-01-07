package main

import (
	"fmt"
	"net/http"
    "github.com/project-catalyst/pkg/server" // Keep one dependency to check vendor?
)

func main() {
	fmt.Println("DEBUG BUILD SUCCESS")
    http.ListenAndServe(":8085", nil)
}
