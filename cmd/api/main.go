package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"greenligh.mohamedattar.top/internal"
)

const version = "1.0.0"

type config struct {
	port int
	env  string
	db   internal.DBConfig
}

type application struct {
	config config
	logger *log.Logger
}

func main() {
	logger := log.New(os.Stdout, "", log.Ldate|log.Ltime)

	err := godotenv.Load()

	if err != nil {
		logger.Fatal("Failed to load the .env file")
	}
	var cfg config

	flag.IntVar(&cfg.port, "port", 8080, "API port")
	flag.StringVar(&cfg.env, "env", "development", "Environment developemnt|staging|production")
	flag.StringVar(&cfg.db.DSN, "dsn", os.Getenv("DB_DSN"), "Postgres DSN")
	flag.IntVar(&cfg.db.MaxOpenConns, "db-max-open-conn", 25, "Max Open Database Connections, default is 25")
	flag.IntVar(&cfg.db.MaxIdleConns, "db-max-idle-conn", 25, "Max Idle Database Connections, default is 25")
	flag.StringVar(&cfg.db.MaxConnIdleTime, "db-max-conn-lifetime", "15m", "Max Database Connection Lifetime, default is 30")

	flag.Parse()

	db, err := internal.OpenDB(cfg.db)
	if err != nil {
		logger.Fatal(err)
	}

	fmt.Println("Connected to db successfully")
	defer db.Close()
	app := &application{
		config: cfg,
		logger: logger,
	}

	router := app.routes()

	srv := &http.Server{
		Addr:         fmt.Sprintf(":%d", cfg.port),
		Handler:      router,
		IdleTimeout:  time.Minute,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
	}

	fmt.Printf("starting %s server on %s\n", cfg.env, srv.Addr)
	err = srv.ListenAndServe()

	logger.Fatal(err)
}
