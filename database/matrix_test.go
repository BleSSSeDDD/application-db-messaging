package database

import (
	"fmt"
	"testing"
)

func BenchmarkPermissionMatrix(b *testing.B) {
	db, err := Init(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	defer db.Close()
	for i := 0; i < 100; i++ {
		letters := "ABCDEFGHIJKLM"
		if i%2 == 1 {
			letters = "NOPQRSTUVWXYZ"
		}
		if err := Create(db, fmt.Sprintf("user%d", i), []rune(letters)...); err != nil {
			b.Fatal(err)
		}
	}

	for b.Loop() {
		users, err := GetAllUsers(db)
		if err != nil {
			b.Fatal(err)
		}
		letters, err := GetAllLetters(db)
		if err != nil {
			b.Fatal(err)
		}
		allowed, err := GetPermissionMatrix(db)
		if err != nil {
			b.Fatal(err)
		}
		count := 0
		for _, user := range users {
			for _, letter := range letters {
				if allowed[user][letter] {
					count++
				}
			}
		}
		if count != 1300 {
			b.Fatalf("expected 1300 permissions, got %d", count)
		}
	}
}
