package bot

import (
	"fmt"
	"strings"

	"github.com/bwmarrin/discordgo"

	"goprices/internal/database"
)

func (b *Bot) handleListar(s *discordgo.Session, i *discordgo.InteractionCreate) {
	respond(s, i, "📋 Carregando seus produtos...")

	products, err := database.GetActiveProducts(b.DB)
	if err != nil {
		editOriginal(s, i, "❌ Erro ao buscar produtos.")
		return
	}

	userID := i.Member.User.ID
	var myProducts []database.TrackedProduct
	for _, p := range products {
		if p.UserID == userID {
			myProducts = append(myProducts, p)
		}
	}

	if len(myProducts) == 0 {
		editOriginal(s, i, "📋 Voce nao esta monitorando nenhum produto.\nUse `/monitorar` para comecar!")
		return
	}

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("📋 **Seus produtos monitorados** (%d)\n\n", len(myProducts)))

	for j, p := range myProducts {
		status := "🟢"
		if p.NotifyEnabled {
			status = fmt.Sprintf("🔔 R$ %.2f", p.NotifyPrice)
		}
		sb.WriteString(fmt.Sprintf(
			"%d. **%s**\n   💰 R$ %.2f | %s\n   🔗 %s\n\n",
			j+1, p.ProductName, p.CurrentPrice, status, p.URL,
		))
	}

	editOriginal(s, i, sb.String())
}
