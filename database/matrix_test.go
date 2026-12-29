package database

import (
	"database/sql"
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

func TestMatrixConflictingClicks(t *testing.T) {
	db := testDB(t)
	if err := Create(db, "Иван", 'А', 'Б'); err != nil {
		t.Fatal(err)
	}
	matrix, err := GetPermissionMatrix(db)
	if err != nil {
		t.Fatal(err)
	}
	user, letter := matrix.Users[0], matrix.Letters[0]
	for _, allowed := range []bool{false, true} {
		stale, err := GetPermissionMatrix(db)
		if err != nil {
			t.Fatal(err)
		}
		if err := matrix.Toggle(db, user, letter); err != nil {
			t.Fatal(err)
		}
		if matrix.Allowed(user, letter) != allowed || !matrix.Allowed(user, matrix.Letters[1]) {
			t.Fatal("toggle did not update only the selected cell")
		}
		if err := stale.Toggle(db, user, letter); err == nil || stale.Allowed(user, letter) == allowed {
			t.Fatal("stale click must fail and leave the snapshot unchanged")
		}
	}
}

func benchmarkDB(b *testing.B) *sql.DB {
	db, err := Init(":memory:")
	if err != nil {
		b.Fatal(err)
	}
	b.Cleanup(func() { db.Close() })
	for i := 0; i < 100; i++ {
		letters := "ABCDEFGHIJKLM"
		if i%2 == 1 {
			letters = "NOPQRSTUVWXYZ"
		}
		if err := Create(db, fmt.Sprintf("user%d", i), []rune(letters)...); err != nil {
			b.Fatal(err)
		}
	}

	return db
}

func BenchmarkMatrixToggle(b *testing.B) {
	db := benchmarkDB(b)
	matrix, err := GetPermissionMatrix(db)
	if err != nil {
		b.Fatal(err)
	}
	for b.Loop() {
		if err := matrix.Toggle(db, matrix.Users[0], matrix.Letters[0]); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkPermissionMatrix(b *testing.B) {
	db := benchmarkDB(b)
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
