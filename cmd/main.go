package main

import (
	"log"

	"github.com/kr0106686/bbs/config"
	"github.com/kr0106686/bbs/internal/app"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		log.Fatalf("faild config load: %s", err)
	}

	app.Run(cfg)
}
