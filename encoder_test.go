package belajar_golang_json

import (
	"encoding/json"
	"os"
	"testing"
)

func TestEncoder(t *testing.T) {
	writer, _ := os.Create("CustomerOut.json")
	encoder := json.NewEncoder(writer)

	customer := Customer{
		FirstName:  "Leon",
		MiddleName: "Siahaan",
		LastName:   "Hinalang",
	}

	encoder.Encode(customer)
}
