package services

import (
	"context"
	"errors"
	"git2post/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func GetUsers(ctx context.Context, pool *pgxpool.Pool) ([]models.Users, error){

	var users []models.Users

	rows, err := pool.Query(
		ctx,
		"SELECT id, name, email, is_Active, created_at FROM users ORDER BY id",
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {
		var user models.Users
		err := rows.Scan(
			&user.ID,
			&user.Name,
			&user.Email,
			&user.Is_active,
			&user.Created_at,
		)

		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return users, nil
}

func GetUser(ctx context.Context , pool *pgxpool.Pool ,id int) (models.Users, error) {

	var user models.Users

	err := pool.QueryRow(
		ctx,
		"SELECT id, name, email, is_active, created_at FROM users WHERE id = $1",
		id,
	).Scan(&user.ID,&user.Name,&user.Email, &user.Is_active, &user.Created_at )

	if errors.Is(err, pgx.ErrNoRows) {
		return models.Users{}, errors.New("User not found")
	}	

	if err != nil {
		return models.Users{}, err
	}

	return user, nil
}

func CreateUser( ctx context.Context, pool *pgxpool.Pool, user models.Users) (models.Users, error) {


	err := pool.QueryRow(
		ctx,
		"INSERT INTO users (name, email, is_active) VALUES ($1,$2,$3) RETURNING id, name, email, is_active, created_at",
		user.Name,
		user.Email,
		user.Is_active,
	).Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.Is_active,
		&user.Created_at,
	)

	if err != nil {
		return models.Users{}, err
	}

	return user, nil

}