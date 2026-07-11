package bot

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"goprices/internal/chart"
	"goprices/internal/database"
)

func (b *Bot) handleHistorico(s *discordgo.Session, i *discordgo.InteractionCreate) {
	url := i.ApplicationCommandData().Options[0].StringValue()

	respond(s, i, "📊 Gerando grafico...")

	product, err := database.GetProductByURL(b.DB, url)
	if err != nil {
		editOriginal(s, i, "❌ Produto nao encontrado. Use `/monitorar` primeiro.")
		return
	}

	records, err := database.GetPriceHistory(b.DB, product.ID)
	if err != nil || len(records) == 0 {
		editOriginal(s, i, "❌ Sem historico de precos disponivel.")
		return
	}

	prices := make([]float64, len(records))
	dates := make([]time.Time, len(records))
	for j, r := range records {
		prices[j] = r.Price
		dates[j] = r.ScrapedAt
	}

	pngData, err := chart.GeneratePriceChart(product.ProductName, prices, dates)
	if err != nil {
		editOriginal(s, i, fmt.Sprintf("❌ Erro ao gerar grafico: %v", err))
		return
	}

	_, err = s.InteractionResponseEdit(i.Interaction, &discordgo.WebhookEdit{
		Content: strPtr(fmt.Sprintf("📈 Historico de **%s**", product.ProductName)),
		Files: []*discordgo.File{
			{
				Name:   "grafico.png",
				Reader: strings.NewReader(string(pngData)),
			},
		},
	})
	if err != nil {
		log.Printf("erro ao editar resposta com grafico: %v", err)
	}
}
