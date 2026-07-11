package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"goprices/internal/database"
)

func (b *Bot) handleParar(s *discordgo.Session, i *discordgo.InteractionCreate) {
	url := i.ApplicationCommandData().Options[0].StringValue()

	respond(s, i, "Parando monitoramento...")

	product, err := database.GetProductByURL(b.DB, url)
	if err != nil {
		editOriginal(s, i, "❌ Produto nao encontrado.")
		return
	}

	if err := database.DeactivateProduct(b.DB, product.ID); err != nil {
		editOriginal(s, i, fmt.Sprintf("❌ Erro ao parar monitoramento: %v", err))
		return
	}

	editOriginal(s, i, fmt.Sprintf("🛑 Monitoramento de **%s** desativado.", product.ProductName))
}
