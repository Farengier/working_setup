package main

import (
	"crypto/ecdsa"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base32"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type accessEntry struct {
	Type    string   `json:"type"`
	Name    string   `json:"name"`
	Actions []string `json:"actions"`
}

type registryClaims struct {
	jwt.RegisteredClaims
	Access []accessEntry `json:"access"`
}

type tokenResponse struct {
	Token       string `json:"token"`
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	IssuedAt    string `json:"issued_at"`
}

func main() {
	keyPEM, err := os.ReadFile("auth/token-key.pem")
	if err != nil {
		log.Fatal(err)
	}
	privKey, err := jwt.ParseECPrivateKeyFromPEM(keyPEM)
	if err != nil {
		log.Fatal(err)
	}
	kid, err := libtrustKID(&privKey.PublicKey)
	if err != nil {
		log.Fatal(err)
	}

	const issuer = "http://localhost:8080/token"

	http.HandleFunc("/token", func(w http.ResponseWriter, r *http.Request) {
		user, pass, ok := r.BasicAuth()
		if !ok || user != "myuser" || pass != "mypassword" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		now := time.Now().UTC()
		ttl := 5 * time.Minute
		jtiBytes := make([]byte, 16)
		_, _ = rand.Read(jtiBytes)

		claims := registryClaims{
			RegisteredClaims: jwt.RegisteredClaims{
				Issuer:    issuer,
				Subject:   user,
				Audience:  jwt.ClaimStrings{r.URL.Query().Get("service")},
				ID:        hex.EncodeToString(jtiBytes),
				IssuedAt:  jwt.NewNumericDate(now),
				NotBefore: jwt.NewNumericDate(now.Add(-10 * time.Second)),
				ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			},
			Access: parseScopes(r.URL.Query()["scope"]),
		}

		tok := jwt.NewWithClaims(jwt.SigningMethodES256, claims)
		tok.Header["kid"] = kid

		signed, err := tok.SignedString(privKey)
		if err != nil {
			http.Error(w, "sign error", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(tokenResponse{
			Token:       signed,
			AccessToken: signed,
			ExpiresIn:   int(ttl.Seconds()),
			IssuedAt:    now.Format(time.RFC3339),
		})
	})

	log.Println("auth server listening on :8080, kid:", kid)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

func libtrustKID(pub *ecdsa.PublicKey) (string, error) {
	der, err := x509.MarshalPKIXPublicKey(pub)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(der)
	b32 := base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(sum[:30])
	parts := make([]string, 0, 12)
	for i := 0; i < len(b32); i += 4 {
		parts = append(parts, b32[i:i+4])
	}
	return strings.Join(parts, ":"), nil
}

func parseScopes(raw []string) []accessEntry {
	out := make([]accessEntry, 0, len(raw))
	for _, s := range raw {
		parts := strings.SplitN(s, ":", 3)
		if len(parts) != 3 {
			continue
		}
		out = append(out, accessEntry{
			Type:    parts[0],
			Name:    parts[1],
			Actions: strings.Split(parts[2], ","),
		})
	}
	return out
}
