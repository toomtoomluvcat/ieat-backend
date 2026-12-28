package main

import (
	"log"

	"ieat-backend/internal/app"
	"ieat-backend/internal/config"
)

// @title           IEAT Backend API
// @version         1.0
// @description     Backend สำหรับแอป POS ที่แปลงรูปภาพเมนูเป็นออเดอร์
// @BasePath        /
// @schemes         http

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	if err := app.Run(cfg); err != nil {
		log.Fatal(err)
	}
}
