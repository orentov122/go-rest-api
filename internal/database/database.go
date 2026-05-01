package database

import (
    "context"
    "fmt"
    "github.com/jackc/pgx/v5/pgxpool"
)

func Connect() (*pgxpool.Pool, error) {
    dsn := "postgres://postgres:password@localhost:5432/mydb"

    dbpool, err := pgxpool.New(context.Background(), dsn)
    if err != nil {
        return nil, fmt.Errorf("ошибка создания пула: %w", err)
    }

    if err := dbpool.Ping(context.Background()); err != nil {
        return nil, fmt.Errorf("не удалось пинговать БД: %w", err)
    }

    return dbpool, nil
}