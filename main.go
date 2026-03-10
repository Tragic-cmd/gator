package main

import (
	"fmt"
	"log"

	"github.com/tragic-cmd/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		log.Fatal(err)
		return
	}
	err = cfg.SetUser("Cody")
	if err != nil {
		log.Fatal(err)
		return
	}
	cfg, err = config.Read()
	if err != nil {
		log.Fatal(err)
		return
	}
	fmt.Println(cfg)
}
