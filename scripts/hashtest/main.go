package main

import (
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	password := "admin123"

	// Generate hash
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		panic(err)
	}
	fmt.Printf("Generated hash for '%s': %s\n", password, string(hash))

	// Verify
	err = bcrypt.CompareHashAndPassword(hash, []byte(password))
	if err != nil {
		fmt.Println("Verification failed:", err)
	} else {
		fmt.Println("Verification successful!")
	}

	// Test existing hash from database
	existingHash := "$2a$10$JON.8vzs/v6QukgN23CZOemNqinhOqgjgiFB.6LpattqAeGoLZiRq"
	err = bcrypt.CompareHashAndPassword([]byte(existingHash), []byte(password))
	if err != nil {
		fmt.Println("Existing hash verification failed:", err)
	} else {
		fmt.Println("Existing hash verification successful!")
	}
}
