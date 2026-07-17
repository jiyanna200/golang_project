package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

var tasks []Task

func tasksHandler(w http.ResponseWriter, r *http.Request) {

	switch r.Method {

	case http.MethodGet:
		json.NewEncoder(w).Encode(tasks)

	case http.MethodPost:
		var task Task

		err := json.NewDecoder(r.Body).Decode(&task)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		task.ID = len(tasks) + 1
		tasks = append(tasks, task)

		json.NewEncoder(w).Encode(task)

	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func taskByIDHandler(w http.ResponseWriter, r *http.Request) {

	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	switch r.Method {

	case http.MethodGet:

		for _, task := range tasks {
			if task.ID == id {
				json.NewEncoder(w).Encode(task)
				return
			}
		}

		http.Error(w, "Task not found", http.StatusNotFound)

	case http.MethodPut:

		for i := range tasks {

			if tasks[i].ID == id {

				var updated Task

				json.NewDecoder(r.Body).Decode(&updated)

				tasks[i].Title = updated.Title
				tasks[i].Done = updated.Done

				json.NewEncoder(w).Encode(tasks[i])
				return
			}
		}

		http.Error(w, "Task not found", http.StatusNotFound)

	case http.MethodDelete:

		for i := range tasks {

			if tasks[i].ID == id {

				tasks = append(tasks[:i], tasks[i+1:]...)

				w.Write([]byte("Task deleted"))
				return
			}
		}

		http.Error(w, "Task not found", http.StatusNotFound)

	default:
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
	}
}

func main() {

	http.HandleFunc("/tasks", tasksHandler)
	http.HandleFunc("/tasks/", taskByIDHandler)

	println("ToDo Service running on :8080")

	http.ListenAndServe(":8080", nil)
}