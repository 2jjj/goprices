package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"goprices/internal/database"
)

func (b *Bot) handleAlerta(s *discordgo.Session, i *discordgo.InteractionCreate) {
	url := i.ApplicationCommandData().Options[0].StringValue()
	preco := i.ApplicationCommandData().Options[1].FloatValue()

	respond(s, i, "🔔 Configurando alerta...")

	product, err := database.GetProductByURL(b.DB, url)
	if err != nil {
		editOriginal(s, i, "❌ Produto nao encontrado. Use `/monitorar` primeiro.")
		return
	}

	if err := database.SetNotifyPrice(b.DB, product.ID, preco); err != nil {
		editOriginal(s, i, fmt.Sprintf("❌ Erro ao configurar alerta: %v", err))
		return
	}

	editOriginal(s, i, fmt.Sprintf(
		"🔔 Alerta configurado para **%s**!\n\n"+
			"💰 Preco atual: **R$ %.2f**\n"+
			"🎯 Preco alvo: **R$ %.2f**\n\n"+
			"Voce sera notificado quando o preco chegar em R$ %.2f ou menos.",
		product.ProductName, product.CurrentPrice, preco, preco,
	))
}
