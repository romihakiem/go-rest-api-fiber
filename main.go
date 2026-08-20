package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	fiberlogger "github.com/gofiber/fiber/v2/middleware/logger"
	fiberrecover "github.com/gofiber/fiber/v2/middleware/recover"

	"go-rest-api-fiber/config"
	"go-rest-api-fiber/routes"
)

func main() {
	// Koneksi database + auto migrate
	db := config.ConnectDB()

	app := fiber.New(fiber.Config{
		AppName: "Go REST API Fiber",
	})

	// Middleware bawaan Fiber: recovery dari panic & logging tiap request
	app.Use(fiberrecover.New())
	app.Use(fiberlogger.New())

	routes.SetupRoutes(app, db)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	// Jalankan server di goroutine terpisah supaya tidak blocking.
	// app.Listen blocking sampai ada error ATAU app.Shutdown() dipanggil
	// (saat itu ia berhenti dan mengembalikan nil, bukan error).
	go func() {
		log.Printf("Server berjalan di port %s", port)
		if err := app.Listen(":" + port); err != nil {
			log.Fatalf("Server gagal dijalankan: %v", err)
		}
	}()

	// ==== Graceful shutdown ====
	// Tunggu sinyal interrupt (Ctrl+C) atau terminate (dari orchestrator/systemd)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("Sinyal shutdown diterima, mematikan server...")

	// app.Shutdown() menunggu semua koneksi aktif selesai (tanpa batas waktu
	// bawaan), jadi kita bungkus dengan timeout manual 10 detik memakai select.
	shutdownDone := make(chan struct{})
	go func() {
		if err := app.Shutdown(); err != nil {
			log.Printf("Error saat shutdown: %v", err)
		}
		close(shutdownDone)
	}()

	select {
	case <-shutdownDone:
		log.Println("Server berhasil dimatikan dengan graceful")
	case <-time.After(10 * time.Second):
		log.Println("Timeout shutdown (10 detik) tercapai, keluar paksa")
	}

	// Tutup koneksi database
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.Close()
	}
}
