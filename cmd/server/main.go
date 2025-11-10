package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"rutasoptimas/internal/routing"
)

func main() {
	http.HandleFunc("/optimal-route", optimalRouteHandler)
	log.Println("Servidor escuchando en :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func optimalRouteHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req routing.RouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Solicitud inválida", http.StatusBadRequest)
		return
	}

	result, err := routing.CalculateOptimalRoute(req)
	if err != nil {
		status := http.StatusBadRequest
		if errors.Is(err, routing.ErrUnreachableTarget) {
			status = http.StatusNotFound
		}
		http.Error(w, err.Error(), status)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(struct {
		FromDepot string   `json:"fromDepot"`
		To        string   `json:"to"`
		Path      []string `json:"path"`
		Distance  float64  `json:"distance"`
	}{
		FromDepot: result.Depot,
		To:        req.AccidentLocation,
		Path:      result.Path,
		Distance:  result.Distance,
	}); err != nil {
		http.Error(w, "No se pudo generar la respuesta", http.StatusInternalServerError)
		return
	}
}

