package main

import (
	"database/sql"
	"fmt"
	"laba3/database"
	"log"
	"maps"
	"slices"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type TextProcessor struct {
	db             *sql.DB
	mainWindow     fyne.Window
	currentUser    int
	username       string
	accessRights   map[rune]bool
	autoRefresh    *time.Timer
	rightsInfo     *widget.Label
	resultsDisplay *widget.Label
}

func CreateTextProcessor(db *sql.DB) *TextProcessor {
	application := app.New()
	application.Settings().SetTheme(theme.DarkTheme())

	window := application.NewWindow("Текст Процессор")
	window.Resize(fyne.NewSize(800, 600))

	textProcessor := &TextProcessor{
		db:           db,
		mainWindow:   window,
		accessRights: make(map[rune]bool),
	}

	textProcessor.displayAuthScreen()

	return textProcessor
}

func (tp *TextProcessor) Launch() {
	tp.mainWindow.ShowAndRun()
}

func (tp *TextProcessor) displayAuthScreen() {
	usernameInput := widget.NewEntry()
	usernameInput.SetPlaceHolder("Ваше имя пользователя")
	usernameInput.OnSubmitted = func(text string) {
		tp.authenticateUser(text)
	}

	authButton := widget.NewButton("Подтвердить вход", func() {
		tp.authenticateUser(usernameInput.Text)
	})
	authButton.Importance = widget.HighImportance

	welcomeText := widget.NewRichTextWithText("Текст Процессор")
	welcomeText.Segments[0].(*widget.TextSegment).Style = widget.RichTextStyle{
		TextStyle: fyne.TextStyle{Bold: true},
	}

	instructionText := widget.NewLabel("Для начала работы введите ваше имя пользователя")

	formContainer := container.NewVBox(
		welcomeText,
		instructionText,
		usernameInput,
		authButton,
	)

	centeredContent := container.NewCenter(formContainer)
	tp.mainWindow.SetContent(centeredContent)
}

func (tp *TextProcessor) authenticateUser(name string) {
	if strings.TrimSpace(name) == "" {
		dialog.ShowError(fmt.Errorf("необходимо указать имя пользователя"), tp.mainWindow)
		return
	}

	userID, err := database.FindUser(tp.db, name)
	if err != nil {
		if err == sql.ErrNoRows {
			dialog.ShowError(fmt.Errorf("пользователь '%s' не зарегистрирован", name), tp.mainWindow)
		} else {
			dialog.ShowError(fmt.Errorf("ошибка подключения к базе: %v", err), tp.mainWindow)
		}
		return
	}

	tp.currentUser = userID
	tp.username = name

	if err := tp.loadAccessRights(); err != nil {
		dialog.ShowError(err, tp.mainWindow)
		return
	}

	log.Printf("Сессия пользователя %s активна. Доступные символы: %v", name, tp.getAccessList())

	tp.displayWorkArea()

	tp.initAutoRefresh()
}

func (tp *TextProcessor) loadAccessRights() error {
	rights, err := database.GetPermissions(tp.db, tp.currentUser)
	if err != nil {
		tp.accessRights = nil
		if tp.rightsInfo != nil {
			tp.rightsInfo.SetText("Не удалось загрузить права доступа")
			tp.resultsDisplay.SetText("")
		}
		return fmt.Errorf("ошибка загрузки прав доступа: %w", err)
	}

	previous := tp.accessRights
	tp.accessRights = make(map[rune]bool)
	for _, right := range rights {
		if len(right) > 0 {
			tp.accessRights[[]rune(right)[0]] = true
		}
	}
	if tp.rightsInfo != nil && (previous == nil || !maps.Equal(previous, tp.accessRights)) {
		tp.rightsInfo.SetText(tp.rightsText())
		tp.resultsDisplay.SetText("")
	}
	return nil
}

func (tp *TextProcessor) rightsText() string {
	return "Разрешенные символы: " + strings.Join(tp.getAccessList(), ", ")
}

func (tp *TextProcessor) getAccessList() []string {
	allowed := make([]string, 0, len(tp.accessRights))
	for char := range tp.accessRights {
		allowed = append(allowed, string(char))
	}
	slices.Sort(allowed)
	return allowed
}

func (tp *TextProcessor) initAutoRefresh() {
	if tp.autoRefresh != nil {
		tp.autoRefresh.Stop()
	}

	session := tp.rightsInfo
	tp.autoRefresh = time.AfterFunc(2*time.Second, func() {
		fyne.Do(func() {
			if tp.rightsInfo != session {
				return
			}
			if err := tp.loadAccessRights(); err != nil {
				log.Print(err)
			}
			tp.initAutoRefresh()
		})
	})
}

func (tp *TextProcessor) displayWorkArea() {
	textInput := widget.NewMultiLineEntry()
	textInput.SetPlaceHolder("Введите ваш текст здесь для обработки...")
	textInput.Wrapping = fyne.TextWrapWord

	resultsDisplay := widget.NewLabel("")
	tp.resultsDisplay = resultsDisplay
	resultsDisplay.Wrapping = fyne.TextWrapWord
	resultsDisplay.TextStyle = fyne.TextStyle{Bold: true}

	processAction := widget.NewButton("Выполнить фильтрацию", func() {
		inputText := textInput.Text
		if strings.TrimSpace(inputText) == "" {
			dialog.ShowInformation("Информация", "Пожалуйста, введите текст для обработки", tp.mainWindow)
			return
		}

		if err := tp.processText(inputText); err != nil {
			dialog.ShowError(err, tp.mainWindow)
		}
	})
	processAction.Importance = widget.HighImportance

	resetAction := widget.NewButton("Сбросить все", func() {
		textInput.SetText("")
		resultsDisplay.SetText("")
	})

	reloadRights := widget.NewButton("Перезагрузить права", func() {
		if err := tp.loadAccessRights(); err != nil {
			dialog.ShowError(err, tp.mainWindow)
			return
		}
		dialog.ShowInformation("Готово", "Права доступа успешно перезагружены", tp.mainWindow)
	})

	endSession := widget.NewButton("Завершить сеанс", func() {
		tp.Shutdown()
		tp.currentUser = 0
		tp.username = ""
		tp.accessRights = make(map[rune]bool)
		tp.displayAuthScreen()
	})

	userProfile := widget.NewLabel(fmt.Sprintf("Текущий пользователь: %s", tp.username))

	tp.rightsInfo = widget.NewLabel(tp.rightsText())

	autoRefreshStatus := widget.NewLabel("Автообновление прав: активно (интервал 2 сек)")

	headerSection := container.NewVBox(
		userProfile,
		tp.rightsInfo,
		autoRefreshStatus,
		widget.NewSeparator(),
	)

	inputSection := container.NewVBox(
		widget.NewLabel("Исходный текст:"),
		textInput,
	)

	controlPanel := container.NewHBox(
		processAction,
		resetAction,
		reloadRights,
	)

	outputSection := container.NewVBox(
		widget.NewLabel("Обработанный текст:"),
		resultsDisplay,
	)

	footerSection := container.NewVBox(
		widget.NewSeparator(),
		endSession,
	)

	mainContent := container.NewVBox(
		headerSection,
		inputSection,
		controlPanel,
		outputSection,
		footerSection,
	)

	scrollableContent := container.NewScroll(mainContent)
	tp.mainWindow.SetContent(scrollableContent)
}

func (tp *TextProcessor) processText(input string) error {
	// Права могли измениться между обновлениями экрана.
	if err := tp.loadAccessRights(); err != nil {
		return err
	}
	tp.resultsDisplay.SetText(tp.applyFilter(input))
	return nil
}

func (tp *TextProcessor) applyFilter(input string) string {
	var filtered strings.Builder

	for _, char := range input {
		if char == ' ' || char == '\n' || char == '\t' || char == '\r' {
			filtered.WriteRune(char)
			continue
		}

		if tp.accessRights[char] {
			filtered.WriteRune(char)
		}
	}

	return filtered.String()
}

func (tp *TextProcessor) Shutdown() {
	if tp.autoRefresh != nil {
		tp.autoRefresh.Stop()
		tp.autoRefresh = nil
	}
	tp.rightsInfo = nil
	tp.resultsDisplay = nil
}

func main() {
	db, err := database.Init("data.db")
	if err != nil {
		log.Fatal("Ошибка инициализации базы данных:", err)
	}
	defer db.Close()

	textProcessor := CreateTextProcessor(db)

	defer textProcessor.Shutdown()

	textProcessor.Launch()
}
