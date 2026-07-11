package bot

import (
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/jmoiron/sqlx"

	"goprices/internal/scheduler"
)

type Bot struct {
	Session   *discordgo.Session
	DB        *sqlx.DB
	Scheduler *scheduler.Scheduler
}

func New(token string, db *sqlx.DB) (*Bot, error) {
	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, fmt.Errorf("falha ao criar sessao Discord: %w", err)
	}

	return &Bot{
		Session: session,
		DB:      db,
	}, nil
}

func (b *Bot) Start() error {
	b.Session.AddHandler(b.handleInteraction)
	b.Session.Identify.Intents = discordgo.IntentsGuildMessages

	if err := b.Session.Open(); err != nil {
		return fmt.Errorf("falha ao abrir conexao: %w", err)
	}

	b.registerCommands()

	b.Scheduler = scheduler.New(b.DB, b.Session)
	go b.Scheduler.Start(30 * time.Minute)

	log.Println("Bot conectado e pronto!")
	return nil
}

func (b *Bot) Close() {
	b.Scheduler.Stop <- struct{}{}
	b.Session.Close()
}

func (b *Bot) registerCommands() {
	appID := b.Session.State.User.ID

	commands := []*discordgo.ApplicationCommand{
		{
			Name:        "monitorar",
			Description: "Monitora o preco de um produto em um site de e-commerce",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "link",
					Description: "Link do produto para monitorar",
					Required:    true,
				},
			},
		},
		{
			Name:        "historico",
			Description: "Mostra o grafico de historico de preco de um produto monitorado",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "link",
					Description: "Link do produto monitorado",
					Required:    true,
				},
			},
		},
		{
			Name:        "parar",
			Description: "Para de monitorar um produto",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "link",
					Description: "Link do produto para parar de monitorar",
					Required:    true,
				},
			},
		},
		{
			Name:        "listar",
			Description: "Lista todos os produtos que voce esta monitorando",
		},
		{
			Name:        "alerta",
			Description: "Define um alerta de preco para um produto",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "link",
					Description: "Link do produto monitorado",
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionNumber,
					Name:        "preco",
					Description: "Preco alvo para o alerta (R$)",
					Required:    true,
				},
			},
		},
		{
			Name:        "desligar-alerta",
			Description: "Desativa o alerta de preco de um produto",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "link",
					Description: "Link do produto",
					Required:    true,
				},
			},
		},
		{
			Name:        "comparar",
			Description: "Compara precos entre dois produtos monitorados",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "link1",
					Description: "Link do primeiro produto",
					Required:    true,
				},
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "link2",
					Description: "Link do segundo produto",
					Required:    true,
				},
			},
		},
		{
			Name:        "stats",
			Description: "Mostra estatisticas de um produto monitorado",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "link",
					Description: "Link do produto monitorado",
					Required:    true,
				},
			},
		},
	}

	for _, cmd := range commands {
		_, err := b.Session.ApplicationCommandCreate(appID, "", cmd)
		if err != nil {
			log.Printf("erro ao registrar comando /%s: %v", cmd.Name, err)
		} else {
			log.Printf("comando /%s registrado", cmd.Name)
		}
	}
}
