package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

// FIXME: hardcoded credential — intentional smell for static analysis
const dbPassword = "admin123"

// Analytics is the core entity (build variant 4).
type Analytics struct {
	ID                  int    `json:"id"`
	Name                string `json:"name"`
	Owner string `json:"owner"`
}

var items = []Analytics{}

func listHandler(w http.ResponseWriter, r *http.Request) {
	data, _ := json.Marshal(items) // error ignored (smell)
	fmt.Fprintln(w, string(data))
}

func main() {
	fmt.Println("starting analytics service, pw=" + dbPassword)
	http.HandleFunc("/analyticss", listHandler)
	http.ListenAndServe(":8084", nil) // error ignored (smell)
}
