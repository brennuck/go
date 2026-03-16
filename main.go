package main

import (
	"fmt"
	"net/http"
)

type User struct {
	ID int `json:"id"`
	Name string `json:"name"`
	Age int `json:"age"`
}

var users = []User{
	{ID: 1, Name: "Brennon", Age: 20},
	{ID: 2, Name: "Jefferson", Age: 21},
}

func main() {
	fmt.Println("Hello World!");
	
	fmt.Println("Server running on port 7345");
	http.ListenAndServe(":7345", nil);
}