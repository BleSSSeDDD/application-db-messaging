package main

import (
	"laba3/database"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2/test"
)

func newTestProcessor(t *testing.T, letters ...rune) *TextProcessor {
	t.Helper()
	db, err := database.Init(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if err := database.Create(db, "Иван", letters...); err != nil {
		t.Fatal(err)
	}
	id, err := database.FindUser(db, "Иван")
	if err != nil {
		t.Fatal(err)
	}
	app := test.NewApp()
	t.Cleanup(app.Quit)
	tp := &TextProcessor{db: db, currentUser: id, mainWindow: app.NewWindow("Test")}
	if err := tp.loadAccessRights(); err != nil {
		t.Fatal(err)
	}
	tp.displayWorkArea()
	return tp
}

func TestReloadPermissionsKeepsWorkArea(t *testing.T) {
	tp := newTestProcessor(t, 'Я')
	area := tp.mainWindow.Content()
	tp.resultsDisplay.SetText("Я")
	if err := tp.loadAccessRights(); err != nil || tp.resultsDisplay.Text != "Я" {
		t.Fatalf("unchanged permissions lost the result: %v", err)
	}

	if err := database.Create(tp.db, "Иван", 'A'); err != nil {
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

func TestFilterRefreshesPermissionsBeforeUse(t *testing.T) {
	tp := newTestProcessor(t, 'Я', 'A')
	if err := tp.processText("ЯA"); err != nil || tp.resultsDisplay.Text != "ЯA" {
		t.Fatalf("initial result %q: %v", tp.resultsDisplay.Text, err)
	}
	if _, err := database.RemoveLetters(tp.db, tp.currentUser, 'Я'); err != nil {
		t.Fatal(err)
	}
	if err := tp.processText("ЯA"); err != nil || tp.resultsDisplay.Text != "A" {
		t.Fatalf("result after revocation %q: %v", tp.resultsDisplay.Text, err)
	}
	if err := tp.db.Close(); err != nil {
		t.Fatal(err)
	}
	if err := tp.processText("ЯA"); err == nil || tp.resultsDisplay.Text != "" || len(tp.accessRights) != 0 {
		t.Fatalf("stale permissions after database failure: %v", err)
	}
}
