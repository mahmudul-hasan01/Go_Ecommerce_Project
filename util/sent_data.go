package util

import (
	"encoding/json"
	"net/http"
)

func SendData(w http.ResponseWriter, data interface{}) {
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(data)
}
