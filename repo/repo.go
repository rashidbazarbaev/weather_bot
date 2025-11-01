package repo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
)

type Repo struct {
	db *pgx.Conn
}

func New(db *pgx.Conn) *Repo {
	return &Repo{
		db: db,
	}
}

func (r *Repo) GetUserCity(ctx context.Context, userID int64) (string, error) {
	var city string

	row := r.db.QueryRow(ctx, "select city from users where userID=$1", userID)
	err := row.Scan(&city)
	if err != nil {
		return "", fmt.Errorf("error row.Scan: %w", err)
	}

	return city, nil
}

func (r *Repo) CreateUser(ctx context.Context, userID int64) error {

}
