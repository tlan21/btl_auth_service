// gen_admin_hash generates a bcrypt hash for an admin password.
//
// Usage:
//
//	go run scripts/gen_admin_hash/main.go YOUR_PASSWORD
//	PASSWORD=YOUR_PASSWORD go run scripts/gen_admin_hash/main.go
//
// The hash is printed to stdout with no trailing newline, ready to paste
// into the migration SQL or an .env file.
//
// Bcrypt cost is fixed at 10 to match the placeholder in migration 008.
package main

import (
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 10

func main() {
	password := ""

	// Priority 1: first CLI argument
	if len(os.Args) > 1 {
		password = os.Args[1]
	}

	// Priority 2: PASSWORD environment variable
	if password == "" {
		password = os.Getenv("PASSWORD")
	}

	if password == "" {
		fmt.Fprintln(os.Stderr, "Error: no password provided.")
		fmt.Fprintln(os.Stderr, "Usage:")
		fmt.Fprintln(os.Stderr, "  go run scripts/gen_admin_hash/main.go YOUR_PASSWORD")
		fmt.Fprintln(os.Stderr, "  PASSWORD=YOUR_PASSWORD go run scripts/gen_admin_hash/main.go")
		os.Exit(1)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcryptCost)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating bcrypt hash: %v\n", err)
		os.Exit(1)
	}

	// Print hash with no trailing newline so it can be piped or embedded directly
	fmt.Print(string(hash))
}
