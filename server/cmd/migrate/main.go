package main

import (
	"database/sql"
	"flag"
	"log"
	"os"
	"time"

	"github.com/joho/godotenv"
	"github.com/lib/pq"
)

func main() {
	var migrationFile = flag.String("f", "", "Path to migration file")
	flag.Parse()

	if len(*migrationFile) == 0 {
		log.Fatal("Path to migration file is required")
	}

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

	migrationContent, err := os.ReadFile(*migrationFile)

	if err != nil {
		log.Fatal(err)
	}

	if len(migrationContent) == 0 {
		log.Fatal("File is empty")
	}

	_, err = db.Exec(string(migrationContent))
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Migration executed")
}
