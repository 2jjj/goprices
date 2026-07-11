package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"goprices/internal/bot"
	"goprices/internal/config"
	"goprices/internal/database"
)

func main() {
	cfg := config.Load()

	if cfg.DiscordToken == "" {
		log.Fatal("DISCORD_TOKEN nao definido. Crie um arquivo .env com seu token.")
	}

	db, err := database.New(cfg.DatabasePath)
	if err != nil {
		log.Fatalf("Erro ao inicializar banco: %v", err)
	}
	defer db.Close()

	b, err := bot.New(cfg.DiscordToken, db)
	if err != nil {
		log.Fatalf("Erro ao criar bot: %v", err)
	}

	if err := b.Start(); err != nil {
		log.Fatalf("Erro ao iniciar bot: %v", err)
	}
	defer b.Close()

	sc := make(chan os.Signal, 1)
	signal.Notify(sc, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-sc

	log.Println("Desligando bot...")
}
