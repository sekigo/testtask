package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

type config struct {
	port int
	env  string
}

type application struct {
	logger *log.Logger
	config *config
}

func main() {

	config := &config{
		port: getEnvInt("PORT", 4000),
		env:  getEnv("ENV", "development"),
	}

	app := &application{
		logger: log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime),
		config: config,
	}

	srv := &http.Server{
		Addr:              fmt.Sprintf(":%d", app.config.port),
		Handler:           app.routes(),
		IdleTimeout:       time.Minute,
		ReadHeaderTimeout: time.Second * 5,
		ReadTimeout:       time.Second * 10,
		WriteTimeout:      time.Second * 10,
	}
	shutdownErr := make(chan error, 1)

	go func() {
		app.logger.Printf("Server is running on port %d as %s environment", app.config.port, app.config.env)
		err := srv.ListenAndServe()
		if err != nil && err != http.ErrServerClosed {
			shutdownErr <- err
		}
		close(shutdownErr)
	}()
	srv.ListenAndServe()

}
