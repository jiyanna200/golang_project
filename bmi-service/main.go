package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type BMIResponse struct {
	BMI      float64 `json:"bmi"`
	Category string  `json:"category"`
}

func bmiHandler(w http.ResponseWriter, r *http.Request) {

	weightStr := r.URL.Query().Get("weight")
	heightStr := r.URL.Query().Get("height")

	weight, err := strconv.ParseFloat(weightStr, 64)
	if err != nil {
		http.Error(w, "Invalid weight", http.StatusBadRequest)
		return
	}

	height, err := strconv.ParseFloat(heightStr, 64)
	if err != nil {
		http.Error(w, "Invalid height", http.StatusBadRequest)
		return
	}

	bmi := weight / (height * height)

	var category string

	switch {
	case bmi < 18.5:
		category = "Underweight"
	case bmi < 25:
		category = "Normal"
	case bmi < 30:
		category = "Overweight"
	default:
		category = "Obese"
	}

	response := BMIResponse{
		BMI:      bmi,
		Category: category,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func main() {

	http.HandleFunc("/bmi", bmiHandler)

	println("BMI Service running on :8080")

	http.ListenAndServe(":8080", nil)
}