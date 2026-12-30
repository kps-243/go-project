// Package idgen génère les identifiants métier lisibles exposés aux
// utilisateurs (ex: BSK-1KH8E7, CMD-1F2S8B, PDT-7D2K8N), par opposition
// aux identifiants techniques auto-incrémentés utilisés en base.
package idgen

import (
	"crypto/rand"
	"fmt"
)

const (
	alphabet      = "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	codeLen       = 6
	PrefixCart    = "BSK"
	PrefixOrder   = "CMD"
	PrefixProduct = "PDT"
)

// New génère un identifiant métier de la forme "PREFIX-XXXXXX", où la
// partie aléatoire est composée de lettres majuscules et de chiffres.
func New(prefix string) string {
	return fmt.Sprintf("%s-%s", prefix, randomCode(codeLen))
}

func randomCode(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = alphabet[randomIndex(len(alphabet))]
	}
	return string(b)
}

func randomIndex(max int) int {
	buf := make([]byte, 1)
	for {
		if _, err := rand.Read(buf); err != nil {
			panic(err)
		}
		// Rejet des valeurs qui introduiraient un biais de modulo.
		if int(buf[0]) < 256-256%max {
			return int(buf[0]) % max
		}
	}
}
