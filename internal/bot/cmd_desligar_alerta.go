package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"goprices/internal/database"
)

func (b *Bot) handleDesligarAlerta(s *discordgo.Session, i *discordgo.InteractionCreate) {
	url := i.ApplicationCommandData().Options[0].StringValue()

	product, err := database.GetProductByURL(b.DB, url)
	if err != nil {
		editOriginal(s, i, "❌ Produto nao encontrado.")
		return
	}

	if err := database.DisableNotify(b.DB, product.ID); err != nil {
		editOriginal(s, i, fmt.Sprintf("❌ Erro ao desativar alerta: %v", err))
		return
	}

	editOriginal(s, i, fmt.Sprintf("🔕 Alerta de **%s** desativado.", product.ProductName))
}
