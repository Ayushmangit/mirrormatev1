package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/Ayushmangit/mirrormatev1/internal/auth"
	"github.com/golang-jwt/jwt/v5"
)

type tokenEntry struct {
	ID    int64  `json:"id"`
	Token string `json:"token"`
}

func main() {
	users := flag.Int("users", 100000, "number of users")
	flag.Parse()

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		fmt.Fprintln(os.Stderr, "JWT_SECRET is required")
		os.Exit(1)
	}

	issuer := os.Getenv("JWT_ISSUER")
	if issuer == "" {
		issuer = "mirrormate"
	}

	audience := os.Getenv("JWT_AUDIENCE")
	if audience == "" {
		audience = "mirrormate"
	}

	authenticator := auth.NewJWTAuthenticator(secret, audience, issuer)

	entries := make([]tokenEntry, 0, *users)

	for id := int64(1); id <= int64(*users); id++ {
		now := time.Now()

		claims := jwt.MapClaims{
			"sub": id,
			"exp": now.Add(72 * time.Hour).Unix(),
			"iat": now.Unix(),
			"nbf": now.Unix(),
			"iss": issuer,
			"aud": audience,
		}

		token, err := authenticator.GenerateToken(claims)
		if err != nil {
			fmt.Fprintf(os.Stderr, "generate token for user %d: %v\n", id, err)
			os.Exit(1)
		}

		entries = append(entries, tokenEntry{
			ID:    id,
			Token: token,
		})
	}

	if err := os.MkdirAll("testdata", 0o755); err != nil {
		panic(err)
	}

	file, err := os.Create(filepath.Join("testdata", "tokens.json"))
	if err != nil {
		panic(err)
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	if err := encoder.Encode(entries); err != nil {
		panic(err)
	}

	fmt.Printf("Generated %d JWTs\n", len(entries))
	fmt.Println("Output: testdata/tokens.json")
}
