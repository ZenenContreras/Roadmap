package repositories

import (
	"context"
	"errors"
	"git2post/internal/models"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PostgresUserRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) *PostgresUserRepository {
    return &PostgresUserRepository{pool: pool}
}

var ErrUserNotFound = errors.New("User not found")

func (r *PostgresUserRepository) GetAll(ctx context.Context) ([]models.Users, error){
	var users []models.Users

	rows, err := r.pool.Query(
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

func (r *PostgresUserRepository) GetById(ctx context.Context, id int) (models.Users, error){
	var user models.Users

	err :=  r.pool.QueryRow(
		ctx,
		"SELECT * FROM users WHERE id = $1",
		id,
	).Scan(&user.ID,&user.Name,&user.Email, &user.Is_active, &user.Created_at )

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows){
			return models.Users{}, ErrUserNotFound
		}

		return models.Users{}, err
	}

	return user, nil 

}

func (r *PostgresUserRepository) Create(ctx context.Context, user models.Users) (models.Users, error){
	err := r.pool.QueryRow(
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

func (r *PostgresUserRepository) Delete(ctx context.Context, id int) error{
	result, err := r.pool.Exec(
		ctx,
		"DELETE from users where id= $1",
		id,
	)

	if err !=nil {
		if result.RowsAffected() == 0 {
			return ErrUserNotFound
		}
		return err
	}

	return nil
}