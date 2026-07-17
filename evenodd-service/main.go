package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Response struct {
	Number int    `json:"number"`
	Result string `json:"result"`
}

func checkNumber(w http.ResponseWriter, r *http.Request) {

	numStr := r.URL.Query().Get("number")

	num, err := strconv.Atoi(numStr)
	if err != nil {
		http.Error(w, "Invalid number", http.StatusBadRequest)
		return
	}

	response := Response{
		Number: num,
	}

	if num%2 == 0 {
		response.Result = "Even"
	} else {
		response.Result = "Odd"
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {

	http.HandleFunc("/check", checkNumber)

	println("Even/Odd Service running on :8080")

	http.ListenAndServe(":8080", nil)
}