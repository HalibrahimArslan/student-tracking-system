// Command server runs the Go Fiber API next to (or instead of) the Next.js Server Actions.
//
//	DB_PATH          SQLite file shared with the Next.js app (default ../data/ogrenci-takip.db)
//	PORT             listen port (default 8080)
//	CORS_ORIGINS     comma-separated allowed origins, e.g. http://localhost:3000 (default: CORS off)
//	WHATSAPP_API_BASE  Graph API address override, for local fake servers only
package main

import (
	"log"
	"os"

	"ogrenci-takip/api/internal/api"
)

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func main() {
	db, err := api.OpenDB(env("DB_PATH", "../data/ogrenci-takip.db"))
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	srv := api.NewServer(db, api.Config{
		AllowedOrigins:  os.Getenv("CORS_ORIGINS"),
		WhatsAppAPIBase: os.Getenv("WHATSAPP_API_BASE"),
	})
	addr := ":" + env("PORT", "8080")
	log.Printf("listening on %s", addr)
	log.Fatal(srv.App().Listen(addr))
}
