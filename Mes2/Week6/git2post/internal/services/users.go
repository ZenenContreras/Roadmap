package services

import (
	"context"
	"errors"
	"git2post/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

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