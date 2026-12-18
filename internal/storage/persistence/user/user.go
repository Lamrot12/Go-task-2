package user

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"user-api/internal/constant/entities"
	apperrors "user-api/internal/constant/errors"
)

type Repository struct {
	db *pgxpool.Pool
}

func NewRepository(db *pgxpool.Pool) *Repository {
	return &Repository{
		db: db,
	}
}

func scanUser(row pgx.Row) (*entities.User, error) {
	var user entities.User
	var age sql.NullInt32

	err := row.Scan(
		&user.ID,
		&user.Name,
		&user.Email,
		&user.PasswordHash,
		&age,
		&user.Role,
		&user.IsActive,
		&user.CreatedAt,
	)
	if err != nil {
		return nil, err
	}

	if age.Valid {
		user.Age = &age.Int32
	}

	return &user, nil
}

func (r *Repository) Create(
	ctx context.Context,
	user *entities.User,
) (*entities.User, error) {
	query := `
		INSERT INTO users (name, email, password_hash, age)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, password_hash, age, role, is_active, created_at
	`

	createdUser, err := scanUser(r.db.QueryRow(
		ctx,
		query,
		user.Name,
		user.Email,
		user.PasswordHash,
		user.Age,
	))
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, apperrors.ErrEmailAlreadyExists
		}

		return nil, fmt.Errorf("creating user: %w", err)
	}

	return createdUser, nil
}

func (r *Repository) GetByID(
	ctx context.Context,
	id int64,
) (*entities.User, error) {
	query := `
		SELECT id, name, email, password_hash, age, role, is_active, created_at
		FROM users
		WHERE id = $1
	`

	user, err := scanUser(r.db.QueryRow(ctx, query, id))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting user by ID: %w", err)
	}

	return user, nil
}

func (r *Repository) GetByEmail(
	ctx context.Context,
	email string,
) (*entities.User, error) {
	query := `
		SELECT id, name, email, password_hash, age, role, is_active, created_at
		FROM users
		WHERE email = $1
	`

	user, err := scanUser(r.db.QueryRow(ctx, query, email))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, apperrors.ErrUserNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("getting user by email: %w", err)
	}

	return user, nil
}

func (r *Repository) GetAll(
	ctx context.Context,
) ([]entities.User, error) {
	query := `
		SELECT id, name, email, password_hash, age, role, is_active, created_at
		FROM users
		ORDER BY id
	`

	rows, err := r.db.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("getting all users: %w", err)
	}
	defer rows.Close()

	users := make([]entities.User, 0)

	for rows.Next() {
		user, err := scanUser(rows)
		if err != nil {
			return nil, fmt.Errorf("scanning user: %w", err)
		}

		users = append(users, *user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterating users: %w", err)
	}

	return users, nil
}

func (r *Repository) Update(
	ctx context.Context,
	user *entities.User,
) error {
	query := `
		UPDATE users
		SET name = $1, email = $2, age = $3
		WHERE id = $4
	`

	result, err := r.db.Exec(
		ctx,
		query,
		user.Name,
		user.Email,
		user.Age,
		user.ID,
	)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return apperrors.ErrEmailAlreadyExists
		}

		return fmt.Errorf("updating user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return apperrors.ErrUserNotFound
	}

	return nil
}

func (r *Repository) Delete(
	ctx context.Context,
	id int64,
) error {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.Exec(ctx, query, id)
	if err != nil {
		return fmt.Errorf("deleting user: %w", err)
	}

	if result.RowsAffected() == 0 {
		return apperrors.ErrUserNotFound
	}

	return nil
}
