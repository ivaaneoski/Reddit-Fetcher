package utils

import (
	"encoding/json"
	"log"
)

// ParseJSONResponse parses the JSON response from Reddit and returns the desired data structure.
func ParseJSONResponse(data []byte, v interface{}) {
	err := json.Unmarshal(data, v)
	if err != nil {
		log.Fatal("Error parsing JSON response:", err)
	}
}