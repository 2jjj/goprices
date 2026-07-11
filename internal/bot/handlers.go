package bot

import (
	"log"

	"github.com/bwmarrin/discordgo"
)

func (b *Bot) handleInteraction(s *discordgo.Session, i *discordgo.InteractionCreate) {
	if i.Type != discordgo.InteractionApplicationCommand {
		return
	}

	switch i.ApplicationCommandData().Name {
	case "monitorar":
		b.handleMonitorar(s, i)
	case "historico":
		b.handleHistorico(s, i)
	case "parar":
		b.handleParar(s, i)
	case "listar":
		b.handleListar(s, i)
	case "alerta":
		b.handleAlerta(s, i)
	case "desligar-alerta":
		b.handleDesligarAlerta(s, i)
	case "comparar":
		b.handleComparar(s, i)
	case "stats":
		b.handleStats(s, i)
	}
}

func respond(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: content,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func editOriginal(s *discordgo.Session, i *discordgo.InteractionCreate, content string) {
	_, err := s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: &content,
	})
	if err != nil {
		log.Printf("erro ao editar interacao: %v", err)
	}
}

func strPtr(s string) *string { return &s }
