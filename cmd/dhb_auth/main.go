package main

import (
	"log"

	"github.com/rydjnet/dhb_auth/internal/app"
)

func main() {
	a := app.New()
	log.Printf("listening on %s", a.Cfg.HTTPAddr)
	log.Fatal(a.Run())
}
