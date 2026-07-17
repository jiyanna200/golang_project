package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type Result struct {
	Result float64 `json:"result"`
}

func celsiusToFahrenheit(w http.ResponseWriter, r *http.Request) {
	cStr := r.URL.Query().Get("c")

	c, err := strconv.ParseFloat(cStr, 64)
	if err != nil {
		http.Error(w, "Invalid Celsius value", http.StatusBadRequest)
		return
	}

	f := (c * 9 / 5) + 32

	json.NewEncoder(w).Encode(Result{
		Result: f,
	})
}

func fahrenheitToCelsius(w http.ResponseWriter, r *http.Request) {
	fStr := r.URL.Query().Get("f")

	f, err := strconv.ParseFloat(fStr, 64)
	if err != nil {
		http.Error(w, "Invalid Fahrenheit value", http.StatusBadRequest)
		return
	}

	c := (f - 32) * 5 / 9

	json.NewEncoder(w).Encode(Result{
		Result: c,
	})
}

func main() {

	http.HandleFunc("/c2f", celsiusToFahrenheit)
	http.HandleFunc("/f2c", fahrenheitToCelsius)

	println("Temperature Converter running on :8080")

	http.ListenAndServe(":8080", nil)
}