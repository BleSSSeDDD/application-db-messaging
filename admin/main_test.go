package main

import (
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
	users, err := database.GetAllUsers(db)
	if err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	defer app.Quit()
	admin := &AdminApp{db: db, window: app.NewWindow("Test")}
	table := admin.createUserTable()

	first, err := database.FindUser(db, users[0])
	if err != nil {
		t.Fatal(err)
	}
	if err := database.DeleteUser(db, first); err != nil {
		t.Fatal(err)
	}
	table.OnSelected(widget.TableCellID{Row: 2, Col: 1})
	rights, err := database.GetPermissionMatrix(db)
	if err != nil || rights[users[1]]["Я"] || !rights[users[2]]["Я"] {
		t.Fatalf("unexpected permissions after removal: %v, %v", rights, err)
	}

	admin.createUserTable().OnSelected(widget.TableCellID{Row: 1, Col: 1})
	rights, err = database.GetPermissionMatrix(db)
	if err != nil || !rights[users[1]]["Я"] || !rights[users[2]]["Я"] {
		t.Fatalf("unexpected permissions after grant: %v, %v", rights, err)
	}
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
