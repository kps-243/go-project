package api

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

var (
	digitsOnly  = regexp.MustCompile(`^\d+$`)
	expiryRegex = regexp.MustCompile(`^(\d{2})/(\d{2}|\d{4})$`)
)

// validateCard vérifie le format des informations bancaires (numéro de
// carte, date d'expiration, CVC). Comme le sujet ne demande pas de se
// brancher à un vrai prestataire de paiement (Stripe), on se contente de
// valider le format et de ne jamais persister ces informations en base.
func validateCard(number, expiry, cvc string) error {
	cleanNumber := regexp.MustCompile(`\s`).ReplaceAllString(number, "")
	if !digitsOnly.MatchString(cleanNumber) || len(cleanNumber) < 13 || len(cleanNumber) > 19 {
		return fmt.Errorf("numéro de carte invalide")
	}

	if !digitsOnly.MatchString(cvc) || (len(cvc) != 3 && len(cvc) != 4) {
		return fmt.Errorf("CVC invalide")
	}

	matches := expiryRegex.FindStringSubmatch(expiry)
	if matches == nil {
		return fmt.Errorf("date d'expiration invalide (format attendu MM/AA)")
	}
	month, _ := strconv.Atoi(matches[1])
	year, _ := strconv.Atoi(matches[2])
	if len(matches[2]) == 2 {
		year += 2000
	}
	if month < 1 || month > 12 {
		return fmt.Errorf("date d'expiration invalide")
	}

	// La carte est valable jusqu'à la fin du mois d'expiration.
	expiresAt := time.Date(year, time.Month(month)+1, 1, 0, 0, 0, 0, time.UTC)
	if time.Now().After(expiresAt) {
		return fmt.Errorf("carte expirée")
	}

	return nil
}
