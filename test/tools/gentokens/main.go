package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type claims struct {
	UserId   int64  `json:"uid"`
	TenantId int64  `json:"tid"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}

func main() {
	secret := flag.String("secret", os.Getenv("JWT_SECRET"), "jwt secret (or JWT_SECRET)")
	tenant := flag.Int64("tenant", 1, "tenant id")
	count := flag.Int("count", 1000, "token count")
	startUser := flag.Int64("start-user", 2000001, "first user id")
	prefix := flag.String("prefix", "load", "username prefix")
	out := flag.String("out", "tokens.txt", "output file")
	flag.Parse()
	if *secret == "" {
		fatal(fmt.Errorf("secret is required (pass -secret or JWT_SECRET)"))
	}
	if *count <= 0 {
		fatal(fmt.Errorf("count must be positive"))
	}

	f, err := os.Create(*out)
	if err != nil {
		fatal(err)
	}
	defer f.Close()
	w := bufio.NewWriter(f)
	defer w.Flush()

	now := time.Now()
	for i := 0; i < *count; i++ {
		uid := *startUser + int64(i)
		c := claims{
			UserId: uid, TenantId: *tenant, Username: fmt.Sprintf("%s%d", *prefix, uid),
			RegisteredClaims: jwt.RegisteredClaims{
				IssuedAt:  jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(now.Add(24 * time.Hour)),
			},
		}
		token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, c).SignedString([]byte(*secret))
		if err != nil {
			fatal(err)
		}
		if _, err := w.WriteString(token + "\n"); err != nil {
			fatal(err)
		}
	}
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
