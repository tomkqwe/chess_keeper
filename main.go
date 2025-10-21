package main

import (
	"context"
	"github.com/jackc/pgx/v5"
	"log"
)

func main() {
	ctx := context.Background()
	connStr := "host=db port=5432 user=chess password=chess dbname=chess sslmode=disable"
	conn, err := pgx.Connect(ctx, connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	err = conn.Ping(ctx)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("connected to db successfully")
}
