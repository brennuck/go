package main

import (
	"fmt"
	"net/http"
)

func main() {
	fmt.Println("Hello World!");
	
	fmt.Println("Server running on port 7345");
	http.ListenAndServe(":7345", nil);
}