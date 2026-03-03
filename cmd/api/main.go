package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/testtask/cmd/api/helpers"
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
		port: helpers.GetenvInt("PORT", 4000),
		env:  helpers.Getenv("ENV", "development"),
	}

	app := &application{
		logger: log.New(os.Stdout, "INFO\t", log.Ldate|log.Ltime),
		config: config,
	}

	srv := &http.Server{
		Addr:    fmt.Sprintf(":%d", app.config.port),
		Handler: app.routes(),
	}

	srv.ListenAndServe()

}
