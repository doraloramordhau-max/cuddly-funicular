package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	s := server.New(logger)
	if err := s.HTTP.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
