package main

import (
	"encoding/json"
	"io"
	"net/http"

	_ "github.com/lib/pq"
)

func respondWithError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)

	type errorResp struct {
		Error string `json:"error"`
	}

	dat, err := json.Marshal(errorResp{Error: msg})
	if err != nil {
		io.WriteString(w, `{"error":"internal error"}`)
		return
	}
	w.Write(dat)
}

func respondWithJSON(w http.ResponseWriter, code int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	dat, err := json.Marshal(payload)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, err.Error())
		return
	}
	w.WriteHeader(code)
	w.Write(dat)
}
