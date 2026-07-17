package main

import (
	"encoding/json"
	"net/http"
)

type Student struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

var students []Student

func getStudents(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(students)
}

func createStudent(w http.ResponseWriter, r *http.Request) {
	var s Student
	json.NewDecoder(r.Body).Decode(&s)
	students = append(students, s)
	json.NewEncoder(w).Encode(s)
}

func main() {
	http.HandleFunc("/students", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			getStudents(w, r)
		} else if r.Method == "POST" {
			createStudent(w, r)
		}
	})

	http.ListenAndServe(":8080", nil)
}