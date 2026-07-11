package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/lib/pq"

	"github.com/nesvera/racing-data/server/internal/device"
)

type HealthResponse struct {
	Status string `json:"status"`
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	var response HealthResponse

	response.Status = "ok"

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)

}

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}

	dbCfg := pq.Config{
		Host:           os.Getenv("POSTGRES_HOST"),
		Database:       os.Getenv("POSTGRES_DB"),
		Port:           5432,
		User:           os.Getenv("POSTGRES_USER"),
		Password:       os.Getenv("POSTGRES_PASS"),
		SSLMode:        "disable",
		ConnectTimeout: 5 * time.Second,
	}

	c, err := pq.NewConnectorConfig(dbCfg)
	if err != nil {
		log.Fatal(err)
	}

	db := sql.OpenDB(c)
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}

	var serverPort string = os.Getenv("SERVER_PORT")
	var serverAddress string = fmt.Sprintf(":%s", serverPort)

	repo := device.NewRepository(db)
	svc := device.NewService(repo)
	handler := device.NewHandler(svc)

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)
	mux.HandleFunc("POST /devices", handler.CreateDeviceHandler)
	mux.HandleFunc("GET /devices", handler.ListDevicesHandler)
	mux.HandleFunc("GET /devices/{id}", handler.GetDeviceHandler)

	log.Fatal(http.ListenAndServe(serverAddress, mux))
}
