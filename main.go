package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"sys-reporter/v2/device"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println(err)
		return
	}
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		fmt.Println("No valid url found")
		return
	}
	connPool, err := pgxpool.New(context.Background(), dbURL)

	if err != nil {
		fmt.Println("Unable to connect to database")
		os.Exit(1)
	}
	defer connPool.Close()
	err = connPool.Ping(context.Background())
	if err != nil {
		fmt.Println("Couldn't connect to databse", err)
		return
	}

	http.HandleFunc("/api/add", func(w http.ResponseWriter, r *http.Request) {
		device.SaveDeviceHandler(w, r, connPool)
	})
	http.HandleFunc("/api/device", func(w http.ResponseWriter, r *http.Request) {
		device.GetDevices(w, r, connPool)
	})
	fmt.Println("Starting server on port :9090.....")
	log.Fatal(http.ListenAndServe(":9090", nil))

}
