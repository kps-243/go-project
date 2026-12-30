// Package config charge la configuration de l'application depuis
// les variables d'environnement (et optionnellement un fichier .env).
package config

import (
	"bufio"
	"os"
	"strings"
)

// Config regroupe les paramètres nécessaires au démarrage du serveur.
type Config struct {
	DatabaseURL string
	HTTPAddr    string
}

// Load lit un éventuel fichier .env à la racine du projet puis construit
// la configuration à partir des variables d'environnement, avec des
// valeurs par défaut raisonnables pour le développement local.
func Load() Config {
	loadDotEnv(".env")

	return Config{
		DatabaseURL: getEnv("DATABASE_URL", "postgres://ecommerce:ecommerce@localhost:5432/ecommerce?sslmode=disable"),
		HTTPAddr:    getEnv("HTTP_ADDR", ":8080"),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

// loadDotEnv lit un fichier au format KEY=VALUE et définit les variables
// d'environnement correspondantes si elles ne sont pas déjà présentes.
// Un fichier absent n'est pas une erreur : on retombe sur les valeurs
// par défaut / l'environnement du shell.
func loadDotEnv(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, value, found := strings.Cut(line, "=")
		if !found {
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		if _, exists := os.LookupEnv(key); !exists {
			os.Setenv(key, value)
		}
	}
}
