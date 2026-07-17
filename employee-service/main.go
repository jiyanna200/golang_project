package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type Employee struct {
	ID     int     `json:"id"`
	Name   string  `json:"name"`
	Role   string  `json:"role"`
	Salary float64 `json:"salary"`
}

var employees []Employee

func employeesHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		json.NewEncoder(w).Encode(employees)

	case http.MethodPost:

		var emp Employee

		err := json.NewDecoder(r.Body).Decode(&emp)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		emp.ID = len(employees) + 1
		employees = append(employees, emp)

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(emp)

	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func employeeByIDHandler(w http.ResponseWriter, r *http.Request) {

	idStr := strings.TrimPrefix(r.URL.Path, "/employees/")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {

	case http.MethodGet:

		for _, emp := range employees {
			if emp.ID == id {
				json.NewEncoder(w).Encode(emp)
				return
			}
		}

		http.Error(w, "Employee not found", http.StatusNotFound)

	case http.MethodPut:

		for i := range employees {

			if employees[i].ID == id {

				var updated Employee

				json.NewDecoder(r.Body).Decode(&updated)

				employees[i].Name = updated.Name
				employees[i].Role = updated.Role
				employees[i].Salary = updated.Salary

				json.NewEncoder(w).Encode(employees[i])
				return
			}
		}

		http.Error(w, "Employee not found", http.StatusNotFound)

	case http.MethodDelete:

		for i := range employees {

			if employees[i].ID == id {

				employees = append(employees[:i], employees[i+1:]...)

				w.Write([]byte("Employee deleted"))
				return
			}
		}

		http.Error(w, "Employee not found", http.StatusNotFound)

	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func main() {

	http.HandleFunc("/employees", employeesHandler)
	http.HandleFunc("/employees/", employeeByIDHandler)

	println("Employee Service running on :8080")

	http.ListenAndServe(":8080", nil)
}