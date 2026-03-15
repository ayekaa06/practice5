package main

import (
	"database/sql"
	"fmt"
)

type Repository struct {
	db *sql.DB
}

func (r *Repository) GetPaginatedUsers(page int, pageSize int, name string, email string, gender string, orderBy string) (PaginatedResponse, error) {

	offset := (page - 1) * pageSize

	query := "SELECT id,name,email,gender,birth_date FROM users WHERE 1=1"

	if name != "" {
		query += fmt.Sprintf(" AND name='%s'", name)
	}

	if email != "" {
		query += fmt.Sprintf(" AND email='%s'", email)
	}

	if gender != "" {
		query += fmt.Sprintf(" AND gender='%s'", gender)
	}

	if orderBy == "" {
		orderBy = "id"
	}

	query += fmt.Sprintf(" ORDER BY %s LIMIT %d OFFSET %d", orderBy, pageSize, offset)

	rows, err := r.db.Query(query)
	if err != nil {
		return PaginatedResponse{}, err
	}

	defer rows.Close()

	var users []User

	for rows.Next() {
		var u User

		err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Gender, &u.BirthDate)
		if err != nil {
			return PaginatedResponse{}, err
		}

		users = append(users, u)
	}

	var total int
	r.db.QueryRow("SELECT COUNT(*) FROM users").Scan(&total)

	return PaginatedResponse{
		Data:       users,
		TotalCount: total,
		Page:       page,
		PageSize:   pageSize,
	}, nil
}
func (r *Repository) GetCommonFriends(user1 int, user2 int) ([]User, error) {

	query := `
	SELECT u.id,u.name,u.email,u.gender,u.birth_date
	FROM users u
	JOIN user_friends f1 ON u.id=f1.friend_id
	JOIN user_friends f2 ON u.id=f2.friend_id
	WHERE f1.user_id=$1 AND f2.user_id=$2
	`

	rows, err := r.db.Query(query, user1, user2)
	if err != nil {
		return nil, err
	}

	defer rows.Close()

	var users []User

	for rows.Next() {
		var u User
		rows.Scan(&u.ID, &u.Name, &u.Email, &u.Gender, &u.BirthDate)
		users = append(users, u)
	}

	return users, nil
}
