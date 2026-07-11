package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"goprices/internal/database"
)

func (b *Bot) handleStats(s *discordgo.Session, i *discordgo.InteractionCreate) {
	url := i.ApplicationCommandData().Options[0].StringValue()

	respond(s, i, "📊 Carregando estatisticas...")

	product, err := database.GetProductByURL(b.DB, url)
	if err != nil {
		editOriginal(s, i, "❌ Produto nao encontrado. Use `/monitorar` primeiro.")
		return
	}

	count, _ := database.GetPriceCount(b.DB, product.ID)
	lowest, _ := database.GetLowestPrice(b.DB, product.ID)
	highest, _ := database.GetHighestPrice(b.DB, product.ID)

	if count == 0 {
		editOriginal(s, i, "❌ Sem dados de preco disponiveis.")
		return
	}

	editOriginal(s, i, fmt.Sprintf(
		"📊 **Estatisticas - %s**\n\n"+
			"💰 Preco atual: **R$ %.2f**\n"+
			"📉 Menor preco: **R$ %.2f**\n"+
			"📈 Maior preco: **R$ %.2f**\n"+
			"🔢 Registros: **%d**\n"+
			"📅 Monitorando desde: **%s**\n\n"+
			"🔗 %s",
		product.ProductName,
		product.CurrentPrice, lowest, highest,
		count,
		product.CreatedAt.Format("02/01/2006"),
		product.URL,
	))
}
