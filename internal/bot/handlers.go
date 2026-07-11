package bot

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/bwmarrin/discordgo"

	"goprices/internal/chart"
	"goprices/internal/database"
	scraperPkg "goprices/internal/scraper"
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
