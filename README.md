# Управление доступом к символам

В админке задаются разрешённые символы для каждого пользователя. Второе приложение проверяет ввод по этим разрешениям.

[Скачать для Windows x64](https://github.com/BleSSSeDDD/application-db-messaging/releases/latest/download/application-db-messaging-windows-amd64.zip). Распакуйте `admin.exe` и `userapp.exe` в одну папку для общей базы SQLite (`data.db`).

Для запуска из исходников нужны Go 1.25.3+, C-компилятор и [зависимости Fyne](https://docs.fyne.io/started/quick/). Запускайте команды из корня проекта в разных терминалах.

```sh
go run ./admin
go run ./userapp
```

Для входа достаточно имени пользователя.

`go test -bench=MatrixToggle -count=5 ./database` · изменение одного права в SQLite в памяти (100×26) · медиана **27 мкс** без отрисовки.

<details>
<summary>Скриншоты</summary>

![Админка](https://github.com/user-attachments/assets/b1d1f7bc-ba22-4f7a-a01e-62425a118cd8)

![Выдача прав](https://github.com/user-attachments/assets/6ed0b20f-f8d5-4926-ab2d-d8bb8e03678d)

![Вход](https://github.com/user-attachments/assets/db5cbf9d-e39c-44f2-a047-20fe096d7867)

![Ввод символов](https://github.com/user-attachments/assets/91240fcd-0483-44f6-af0a-19483ef2d9e8)

</details>
