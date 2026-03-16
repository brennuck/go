package main

import (
	"fmt"
	"net/http"
	"encoding/json"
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

func getUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json");
	json.NewEncoder(w).Encode(users);
}

func main() {
	fmt.Println("Hello World!");

	http.HandleFunc("/users", getUsers);
	
	fmt.Println("Server running on port 7345");
	http.ListenAndServe(":7345", nil);
}