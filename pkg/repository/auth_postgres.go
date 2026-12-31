package repository

import (
	todo "auth_todo"
	"fmt"

	"github.com/jmoiron/sqlx"
)

type AuthPostgres struct {
	db *sqlx.DB
}

func NewAuthPostgres(db *sqlx.DB) *AuthPostgres {
	return &AuthPostgres{db: db}
}

func (r *AuthPostgres) CreateUser(newUser todo.SignUpInput) (int, error) {
	var id int

	query := fmt.Sprintf(
		`
		INSERT INTO %s (name, username, password_hash)
		VALUES ($1, $2, $3)
		RETURNING id
		`,
		usersTable,
	)

	row := r.db.QueryRow(query, newUser.Name, newUser.Username, newUser.Password)
	if err := row.Scan(&id); err != nil {
		return 0, err
	}

	return id, nil
}

func (r *AuthPostgres) GetUser(username string) (todo.User, error) {
	var user todo.User

	query := fmt.Sprintf(
		`
		SELECT id, password_hash
		FROM %s
		WHERE username = $1
		`,
		usersTable,
	)

	err := r.db.Get(&user, query, username)

	return user, err
}
