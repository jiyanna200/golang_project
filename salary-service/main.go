package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type SalaryResponse struct {
	BasicSalary float64 `json:"basic_salary"`
	HRA         float64 `json:"hra"`
	DA          float64 `json:"da"`
	TotalSalary float64 `json:"total_salary"`
}

func salaryHandler(w http.ResponseWriter, r *http.Request) {

	basicStr := r.URL.Query().Get("basic")

	basic, err := strconv.ParseFloat(basicStr, 64)
	if err != nil {
		http.Error(w, "Invalid basic salary", http.StatusBadRequest)
		return
	}

	hra := basic * 0.20 // 20%
	da := basic * 0.10  // 10%

	total := basic + hra + da

	response := SalaryResponse{
		BasicSalary: basic,
		HRA:         hra,
		DA:          da,
		TotalSalary: total,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {

	http.HandleFunc("/salary", salaryHandler)

	println("Salary Service running on :8080")

	http.ListenAndServe(":8080", nil)
}