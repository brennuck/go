package main

import (
	"fmt"
	"net/http"
	"encoding/json"
	"strconv"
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

func getUser(w http.ResponseWriter, r *http.Request) {
	idString := r.URL.Path[len("/users/"):];

	id, err := strconv.Atoi(idString);
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest);
		return;
	}

	for _, user := range users {
		if user.ID == id {
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return;
		}
	}

	http.Error(w, "user not found", http.StatusNotFound);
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

func editUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idString := r.URL.Path[len("/users/edit/"):]
	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var updatedUser User
	err = json.NewDecoder(r.Body).Decode(&updatedUser)
	if err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	for i, user := range users {
		if user.ID == id {
			updatedUser.ID = user.ID
			users[i] = updatedUser
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(updatedUser)
			return
		}
	}

	http.Error(w, "user not found", http.StatusNotFound)
}

func deleteUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idString := r.URL.Path[len("/users/delete/"):]
	id, err := strconv.Atoi(idString)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	for i, user := range users {
		if user.ID == id {
			users = append(users[:i], users[i+1:]...)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
			return
		}
	}

	http.Error(w, "user not found", http.StatusNotFound)
}

func main() {
	fmt.Println("Hello World!")

	http.HandleFunc("/users", getUsers)
	http.HandleFunc("/users/", getUser)
	http.HandleFunc("/users/create", createUser)
	http.HandleFunc("/users/edit/", editUser)
	http.HandleFunc("/users/delete/", deleteUser)

	fmt.Println("Server running on port 7345")
	http.ListenAndServe(":7345", nil)
}