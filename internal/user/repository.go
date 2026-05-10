package user

import (
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{
		db: db,
	}
}

func (r *Repository) FindUserByEmail(email string) (*User, error) {
	var user User
	query := `
		SELECT id, name, last_name, email, password FROM users where email = $1
	`
	err := r.db.QueryRow(query, email).Scan(&user.ID, &user.Name, &user.LastName, &user.Email, &user.Password)
	if err != nil {

		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil

}

func (r *Repository) GetUserInfo(userID int) (*UserResponse, error) {
	var user UserResponse

	query := `
		SELECT name, last_name, email FROM users WHERE id = $1
	`
	err := r.db.QueryRow(query, userID).Scan(&user.Name, &user.LastName, &user.Email)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}

func (r *Repository) CreateUser(user User) (int64, error) {

	query1 := `
        SELECT COUNT(*) FROM users WHERE email = $1
    `
	var count int
	err := r.db.QueryRow(query1, user.Email).Scan(&count)
	if err != nil {
		return 0, err
	}
	if count > 0 {
		return 0, ErrUserAlreadyExists
	}

	query2 := `
        INSERT INTO users (name, last_name, email, password)
        VALUES ($1, $2, $3, $4)
        RETURNING id
    `

	var id int64
	err = r.db.QueryRow(
		query2,
		user.Name,
		user.LastName,
		user.Email,
		user.Password,
	).Scan(&id)
	if err != nil {
		return 0, err
	}

	return id, nil
}

func (r *Repository) UpdateUser(user User) error {
	query := `UPDATE users
        SET name = $1, last_name = $2, email = $3
        WHERE id = $4`

	result, err := r.db.Exec(query, user.Name, user.LastName, user.Email, user.ID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return ErrUserNotFound
	}

	return nil
}

func (r *Repository) UpdateUserPassword(userID int, password string) error {
	query := `
		UPDATE users SET password = $1 WHERE id = $2
	`

	result, err := r.db.Exec(query, password, userID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if rowsAffected == 0 {
		return ErrUserNotFound
	}
	return nil
}

func (r *Repository) DeleteUser(id int) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.Exec(query, id)

	if err != nil {
		return err
	}

	deleted, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if deleted == 0 {
		return ErrUserNotFound
	}
	return nil
}
