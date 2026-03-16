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

func createUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed);
		return;
	}

	var newUser User;
	err := json.NewDecoder(r.Body).Decode(&newUser);
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest);
		return;
	}

	newUser.ID = len(users) + 1;
	users = append(users, newUser);

	w.Header().Set("Content-Type", "application/json");
	w.WriteHeader(http.StatusCreated);
	json.NewEncoder(w).Encode(newUser);
}

func main() {
	fmt.Println("Hello World!");

	http.HandleFunc("/users", getUsers);
	http.HandleFunc("/users/create", createUser);

	fmt.Println("Server running on port 7345");
	http.ListenAndServe(":7345", nil);
}