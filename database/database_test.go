package database

import (
	"database/sql"
	"path/filepath"
	"slices"
	"testing"
)

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := Init(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func TestGrantRejectsDeletedIDs(t *testing.T) {
	db := testDB(t)
	user, err := CreateUser(db, "Иван")
	if err != nil {
		t.Fatal(err)
	}
	letter, err := CreateLetter(db, 'А')
	if err != nil {
		t.Fatal(err)
	}
	if err := Grant(db, user, letter); err != nil {
		t.Fatal(err)
	}
	if err := DeleteLetter(db, letter); err != nil {
		t.Fatal(err)
	}
	if err := Grant(db, user, letter); err == nil {
		t.Error("granted a deleted letter")
	}

	// Hold the first connection so the next grant uses another one.
	conn, err := db.Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if err := DeleteUser(db, user); err != nil {
		t.Fatal(err)
	}
	letter, err = CreateLetter(db, 'Б')
	if err != nil {
		t.Fatal(err)
	}
	if err := Grant(db, user, letter); err == nil {
		t.Error("granted a permission to a deleted user")
	}
}

func TestCreateRollsBackOnFailedGrant(t *testing.T) {
	db := testDB(t)
	_, err := db.Exec(`CREATE TRIGGER fail_second BEFORE INSERT ON user_letters
		WHEN (SELECT count(*) FROM user_letters) > 0
		BEGIN SELECT RAISE(ABORT, 'grant failed'); END`)
	if err != nil {
		t.Fatal(err)
	}
	if err := Create(db, "Иван", 'А', 'Б'); err == nil {
		t.Fatal("expected grant to fail")
	}
	if _, err := FindUser(db, "Иван"); err != sql.ErrNoRows {
		t.Errorf("user was not rolled back: %v", err)
	}
	if letters, err := GetAllLetters(db); err != nil || len(letters) != 0 {
		t.Errorf("letters after rollback: %v, %v", letters, err)
	}
}

func TestRemoveLetters(t *testing.T) {
	db := testDB(t)
	if err := Create(db, "Иван", 'Я', 'A', 'A'); err != nil {
		t.Fatal(err)
	}
	id, err := FindUser(db, "Иван")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []bool{true, false} {
		changed, err := RemoveLetters(db, id, 'Я', 'Б')
		if err != nil || changed != want {
			t.Fatalf("changed = %v, want %v, err = %v", changed, want, err)
		}
	}
	if got, err := GetPermissions(db, id); err != nil || !slices.Equal(got, []string{"A"}) {
		t.Fatalf("permissions: %v, %v", got, err)
	}
}

func TestRemoveLettersRollsBackOnFailure(t *testing.T) {
	db := testDB(t)
	if err := Create(db, "Иван", 'Я', 'A'); err != nil {
		t.Fatal(err)
	}
	id, err := FindUser(db, "Иван")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TRIGGER fail_second BEFORE DELETE ON user_letters
		WHEN (SELECT count(*) FROM user_letters) = 1
		BEGIN SELECT RAISE(ABORT, 'delete failed'); END`)
	if err != nil {
		t.Fatal(err)
	}
	if changed, err := RemoveLetters(db, id, 'Я', 'A'); err == nil || changed {
		t.Fatalf("changed = %v, err = %v", changed, err)
	}
	if got, err := GetPermissions(db, id); err != nil || len(got) != 2 {
		t.Fatalf("permissions after rollback: %v, %v", got, err)
	}
}

func TestDeleteUserKeepsPermissionsOnFailure(t *testing.T) {
	db := testDB(t)
	if err := Create(db, "Иван", 'Я'); err != nil {
		t.Fatal(err)
	}
	id, err := FindUser(db, "Иван")
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.Exec(`CREATE TRIGGER fail_delete BEFORE DELETE ON users
		BEGIN SELECT RAISE(ABORT, 'delete failed'); END`)
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteUser(db, id); err == nil {
		t.Fatal("expected delete to fail")
	}
	if got, err := GetPermissions(db, id); err != nil || !slices.Equal(got, []string{"Я"}) {
		t.Fatalf("permissions after rollback: %v, %v", got, err)
	}
}
