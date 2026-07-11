package bot

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"goprices/internal/database"
	scraperPkg "goprices/internal/scraper"
)

func (b *Bot) handleMonitorar(s *discordgo.Session, i *discordgo.InteractionCreate) {
	url := i.ApplicationCommandData().Options[0].StringValue()

	respond(s, i, "🔍 Verificando preco do produto...")

	existing, _ := database.GetProductByURL(b.DB, url)
	if existing != nil {
		editOriginal(s, i,
			"⚠️ Esse produto ja esta sendo monitorado! Use `/historico` para ver o grafico.")
		return
	}

	sc := scraperPkg.New()
	result, err := sc.Scrape(url)
	if err != nil {
		editOriginal(s, i, fmt.Sprintf("❌ Erro ao raspar o preco: %v", err))
		return
	}
	if result == nil {
		editOriginal(s, i, "❌ Site ainda nao suportado. O bot suporta Amazon por enquanto.")
		return
	}
	if result.Price == 0 {
		editOriginal(s, i, "❌ Nao conseguiu extrair o preco. O link esta correto?")
		return
	}

	product := database.TrackedProduct{
		UserID:       i.Member.User.ID,
		ChannelID:    i.ChannelID,
		URL:          url,
		Site:         scraperPkg.DetectSite(url),
		ProductName:  result.Name,
		CurrentPrice: result.Price,
		Active:       true,
	}

	productID, err := database.InsertProduct(b.DB, product)
	if err != nil {
		editOriginal(s, i, fmt.Sprintf("❌ Erro ao salvar produto: %v", err))
		return
	}

	priceRecord := database.PriceRecord{
		ProductID: productID,
		Price:     result.Price,
		Currency:  result.Currency,
	}
	if err := database.InsertPrice(b.DB, priceRecord); err != nil {
		editOriginal(s, i, fmt.Sprintf("❌ Erro ao salvar historico: %v", err))
		return
	}

	editOriginal(s, i, fmt.Sprintf(
		"✅ Monitorando **%s**\n💰 Preco atual: **R$ %.2f**\n🔗 %s\n\n"+
			"Use `/historico` para ver o grafico de precos.\n"+
			"Use `/alerta` para receber notificacao quando o preco baixar.",
		result.Name, result.Price, url,
	))
}
