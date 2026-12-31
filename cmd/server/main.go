// Command server démarre l'API HTTP de la plateforme e-commerce.
package main

import (
	"log"
	"net/http"

	"go-project/internal/api"
	"go-project/internal/config"
	"go-project/internal/store"
)

func main() {
	cfg := config.Load()

	db, err := store.Open(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("base de données indisponible: %v", err)
	}
	defer db.Close()

	a := &api.API{
		Users:    store.NewUserStore(db),
		Sessions: store.NewSessionStore(db),
		Products: store.NewProductStore(db),
		Carts:    store.NewCartStore(db),
		Orders:   store.NewOrderStore(db),
	}

	log.Printf("serveur API à l'écoute sur %s", cfg.HTTPAddr)
	if err := http.ListenAndServe(cfg.HTTPAddr, a.NewRouter()); err != nil {
		log.Fatalf("serveur arrêté: %v", err)
	}
}
