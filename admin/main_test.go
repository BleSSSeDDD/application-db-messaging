package main

import (
	"database/sql"
	"laba3/database"
	"slices"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

func TestMatrixClickUsesDisplayedUser(t *testing.T) {
	db, err := database.Init(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, name := range []string{"Анна", "Борис", "Вера"} {
		if err := database.Create(db, name, 'Я'); err != nil {
			t.Fatal(err)
		}
	}
	app := test.NewApp()
	defer app.Quit()
	admin := &AdminApp{db: db, window: app.NewWindow("Test")}
	admin.window.SetContent(admin.createMatrixTab())
	table := admin.matrixScroll.Content.(*widget.Table)

	first, err := database.FindUser(db, "Анна")
	if err != nil {
		t.Fatal(err)
	}
	if err := database.DeleteUser(db, first); err != nil {
		t.Fatal(err)
	}
	cell := widget.TableCellID{Row: 2, Col: 1}
	table.Select(cell)
	checkPermissions(t, db, "Борис")
	checkPermissions(t, db, "Вера", "Я")

	table.Select(cell)
	if admin.matrixScroll.Content != table {
		t.Fatal("successful click replaced the table")
	}
	checkPermissions(t, db, "Борис", "Я")
	checkPermissions(t, db, "Вера", "Я")

	admin.refreshMatrix()
	updated := admin.matrixScroll.Content.(*widget.Table)
	if rows, _ := updated.Length(); rows != 3 {
		t.Fatalf("expected header and two users after refresh, got %d rows", rows)
	}
}

func checkPermissions(t *testing.T, db *sql.DB, name string, want ...string) {
	t.Helper()
	id, err := database.FindUser(db, name)
	if err != nil {
		t.Fatal(err)
	}
	got, err := database.GetPermissions(db, id)
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("permissions for %s: got %v, want %v, err = %v", name, got, want, err)
	}
}

func TestMatrixClickIgnoresRecreatedUser(t *testing.T) {
	db, err := database.Init(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.Create(db, "Анна", 'Я'); err != nil {
		t.Fatal(err)
	}
	id, err := database.FindUser(db, "Анна")
	if err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	defer app.Quit()
	admin := &AdminApp{db: db, window: app.NewWindow("Test")}
	admin.window.SetContent(admin.createMatrixTab())
	table := admin.matrixScroll.Content.(*widget.Table)

	if err := database.DeleteUser(db, id); err != nil {
		t.Fatal(err)
	}
	if err := database.Create(db, "Анна", 'Я'); err != nil {
		t.Fatal(err)
	}
	cell := widget.TableCellID{Row: 1, Col: 1}
	table.Select(cell)
	checkPermissions(t, db, "Анна", "Я")
	updated := admin.matrixScroll.Content.(*widget.Table)
	if updated == table {
		t.Fatal("stale click did not reload the table")
	}
	updated.Select(cell)
	checkPermissions(t, db, "Анна")
}

func TestUserNames(t *testing.T) {
	name := strings.Repeat("Я", 256)
	if err := validateUserList("Иван\r\n" + name); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"  ", name + "a"} {
		if validateUserName(bad) == nil {
			t.Errorf("expected invalid name %q", bad)
		}
	}
}

func TestParseLetters(t *testing.T) {
	input := "А, Б;В\r\nГ\tД"
	if err := validateLetters(input); err != nil {
		t.Fatal(err)
	}
	if got := parseLetters(input); !slices.Equal(got, []rune("АБВГД")) {
		t.Fatalf("got %q", string(got))
	}
	if validateLetters("А, 5") == nil {
		t.Fatal("expected invalid letter")
	}
}
