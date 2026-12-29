package database

import (
	"fmt"
	"testing"
)

func TestMatrixRejectsStaleGrant(t *testing.T) {
	db := testDB(t)
	user, err := CreateUser(db, "Иван")
	if err != nil {
		t.Fatal(err)
	}
	letter, err := CreateLetter(db, 'А')
	if err != nil {
		t.Fatal(err)
	}
	matrix, err := GetPermissionMatrix(db)
	if err != nil {
		t.Fatal(err)
	}
	if err := UpdateLetter(db, letter, 'Б'); err != nil {
		t.Fatal(err)
	}
	if err := matrix.Toggle(db, matrix.Users[0], matrix.Letters[0]); err == nil {
		t.Fatal("granted a renamed letter")
	}
	if got, err := GetPermissions(db, user); err != nil || len(got) != 0 {
		t.Fatalf("permissions after stale click: %v, %v", got, err)
	}
}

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
		matrix, err := GetPermissionMatrix(db)
		if err != nil {
			b.Fatal(err)
		}
		count := 0
		for _, user := range matrix.Users {
			for _, letter := range matrix.Letters {
				if matrix.Allowed(user, letter) {
					count++
				}
			}
		}
		if count != 1300 {
			b.Fatalf("expected 1300 permissions, got %d", count)
		}
	}
}
