package main

import (
	"laba3/database"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestReloadPermissionsKeepsWorkArea(t *testing.T) {
	db, err := database.Init(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := database.Create(db, "Иван", 'Я'); err != nil {
		t.Fatal(err)
	}
	id, err := database.FindUser(db, "Иван")
	if err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	defer app.Quit()
	tp := &TextProcessor{db: db, currentUser: id, mainWindow: app.NewWindow("Test")}
	if err := tp.loadAccessRights(); err != nil {
		t.Fatal(err)
	}
	tp.displayWorkArea()
	area := tp.mainWindow.Content()
	tp.resultsDisplay.SetText("Я")
	if err := tp.loadAccessRights(); err != nil || tp.resultsDisplay.Text != "Я" {
		t.Fatalf("unchanged permissions lost the result: %v", err)
	}

	if err := database.Create(db, "Иван", 'A'); err != nil {
		t.Fatal(err)
	}
	if err := tp.loadAccessRights(); err != nil {
		t.Fatal(err)
	}
	if tp.mainWindow.Content() != area || tp.resultsDisplay.Text != "" {
		t.Fatal("expected to keep the input and clear the outdated result")
	}
	if got := tp.applyFilter("Я A Б"); got != "Я A " {
		t.Errorf("filtered text = %q", got)
	}
	if tp.rightsInfo.Text != "Разрешенные символы: A, Я" {
		t.Errorf("rights = %q", tp.rightsInfo.Text)
	}
}
