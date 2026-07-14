package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
)

type Result struct {
	Result float64 `json:"result"`
}

func calculate(w http.ResponseWriter, r *http.Request, op string) {
	aStr := r.URL.Query().Get("a")
	bStr := r.URL.Query().Get("b")

	a, err := strconv.ParseFloat(aStr, 64)
	if err != nil {
		http.Error(w, "invalid value for a", http.StatusBadRequest)
		return
	}

	b, err := strconv.ParseFloat(bStr, 64)
	if err != nil {
		http.Error(w, "invalid value for b", http.StatusBadRequest)
		return
	}

	var result float64

	switch op {
	case "add":
		result = a + b
	case "sub":
		result = a - b
	case "mul":
		result = a * b
	case "div":
		if b == 0 {
			http.Error(w, "division by zero", http.StatusBadRequest)
			return
		}
		result = a / b
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Result{
		Result: result,
	})
}

func addHandler(w http.ResponseWriter, r *http.Request) {
	calculate(w, r, "add")
}

func subHandler(w http.ResponseWriter, r *http.Request) {
	calculate(w, r, "sub")
}

func mulHandler(w http.ResponseWriter, r *http.Request) {
	calculate(w, r, "mul")
}

func divHandler(w http.ResponseWriter, r *http.Request) {
	calculate(w, r, "div")
}

func main() {
	http.HandleFunc("/add", addHandler)
	http.HandleFunc("/sub", subHandler)
	http.HandleFunc("/mul", mulHandler)
	http.HandleFunc("/div", divHandler)

	log.Println("Calculator service running on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}