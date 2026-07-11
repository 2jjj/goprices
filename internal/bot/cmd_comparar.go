package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"goprices/internal/database"
)

func (b *Bot) handleComparar(s *discordgo.Session, i *discordgo.InteractionCreate) {
	url1 := i.ApplicationCommandData().Options[0].StringValue()
	url2 := i.ApplicationCommandData().Options[1].StringValue()

	respond(s, i, "🔄 Comparando precos...")

	p1, err := database.GetProductByURL(b.DB, url1)
	if err != nil {
		editOriginal(s, i, fmt.Sprintf("❌ Produto 1 nao encontrado: %s", url1))
		return
	}
	p2, err := database.GetProductByURL(b.DB, url2)
	if err != nil {
		editOriginal(s, i, fmt.Sprintf("❌ Produto 2 nao encontrado: %s", url2))
		return
	}

	// simples, so precisa de um vencedor
	cheaper := ""
	diferenca := p1.CurrentPrice - p2.CurrentPrice

	if p1.CurrentPrice < p2.CurrentPrice {
		cheaper = p1.ProductName
	} else if p2.CurrentPrice < p1.CurrentPrice {
		cheaper = p2.ProductName
	} else {
		cheaper = "Empate!"
	}

	if diferenca < 0 {
		diferenca = -diferenca
	}

	editOriginal(s, i, fmt.Sprintf(
		"📊 **Comparacao de Precos**\n\n"+
			"1️⃣ **%s**\n   💰 R$ %.2f | 🔗 %s\n\n"+
			"2️⃣ **%s**\n   💰 R$ %.2f | 🔗 %s\n\n"+
			"🏆 **Mais barato:** %s\n"+
			"📉 **Diferenca:** R$ %.2f",
		p1.ProductName, p1.CurrentPrice, p1.URL,
		p2.ProductName, p2.CurrentPrice, p2.URL,
		cheaper, diferenca,
	))
}
