package database

import (
	"database/sql"
	"errors"
)

type MatrixEntry struct {
	ID    int
	Label string
}

type PermissionMatrix struct {
	Users, Letters []MatrixEntry
	allowed        map[[2]int]bool
}

func matrixEntries(tx *sql.Tx, query string) ([]MatrixEntry, error) {
	rows, err := tx.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var entries []MatrixEntry
	for rows.Next() {
		var entry MatrixEntry
		if err := rows.Scan(&entry.ID, &entry.Label); err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, rows.Err()
}

func GetPermissionMatrix(db *sql.DB) (PermissionMatrix, error) {
	var matrix PermissionMatrix
	err := inTransaction(db, func(tx *sql.Tx) error {
		var err error
		matrix.Users, err = matrixEntries(tx, "SELECT id, name FROM users ORDER BY id")
		if err != nil {
			return err
		}
		matrix.Letters, err = matrixEntries(tx, "SELECT id, char FROM letters ORDER BY id")
		if err != nil {
			return err
		}
		rows, err := tx.Query("SELECT user_id, letter_id FROM user_letters")
		if err != nil {
			return err
		}
		defer rows.Close()

		matrix.allowed = make(map[[2]int]bool)
		for rows.Next() {
			var key [2]int
			if err := rows.Scan(&key[0], &key[1]); err != nil {
				return err
			}
			matrix.allowed[key] = true
		}
		return rows.Err()
	})
	return matrix, err
}

func (m PermissionMatrix) Allowed(user, letter MatrixEntry) bool {
	return m.allowed[[2]int{user.ID, letter.ID}]
}

func (m PermissionMatrix) Toggle(db *sql.DB, user, letter MatrixEntry) error {
	if m.allowed == nil {
		return errors.New("матрица прав не загружена")
	}
	key := [2]int{user.ID, letter.ID}
	allowed := m.allowed[key]
	// Check the displayed IDs and labels in the same statement as the write.
	query := `INSERT INTO user_letters (user_id, letter_id)
		SELECT u.id, l.id FROM users u, letters l
		WHERE u.id = ? AND u.name = ? AND l.id = ? AND l.char = ?
		ON CONFLICT(user_id, letter_id) DO NOTHING`
	if allowed {
		query = `DELETE FROM user_letters
			WHERE user_id = (SELECT id FROM users WHERE id = ? AND name = ?)
			AND letter_id = (SELECT id FROM letters WHERE id = ? AND char = ?)`
	}
	result, err := db.Exec(query, user.ID, user.Label, letter.ID, letter.Label)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return errors.New("матрица устарела, проверьте права в обновлённой таблице")
	}
	if allowed {
		delete(m.allowed, key)
	} else {
		m.allowed[key] = true
	}
	return nil
}
