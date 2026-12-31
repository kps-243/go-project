package api

import (
	"encoding/json"
	"log"
	"net/http"
)

// writeJSON encode v en JSON dans la réponse avec le code HTTP donné.
func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// writeError renvoie une erreur JSON uniforme : {"error": "message"}.
func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

// writeInternalError logge l'erreur réelle côté serveur (pour le débogage)
// et renvoie un message générique au client, sans détail d'implémentation.
func writeInternalError(w http.ResponseWriter, err error) {
	log.Printf("erreur interne: %v", err)
	writeError(w, http.StatusInternalServerError, "erreur serveur")
}

// readJSON décode le corps de la requête dans v.
func readJSON(r *http.Request, v any) error {
	defer r.Body.Close()
	return json.NewDecoder(r.Body).Decode(v)
}
