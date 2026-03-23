package main

import (
	"log"

	"github.com/alonsoF100/final-sprint/pkg/db"
	"github.com/alonsoF100/final-sprint/pkg/server"
)

func main() {
	if err := db.Init(); err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	if err := server.Start(); err != nil {
		log.Fatal(err)
	}
}
