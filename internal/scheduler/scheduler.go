package scheduler

import (
	"fmt"
	"log"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/jmoiron/sqlx"

	"goprices/internal/database"
	"goprices/internal/scraper"
)

type Scheduler struct {
	DB      *sqlx.DB
	Session *discordgo.Session
	Scraper *scraper.Scraper
	Stop    chan struct{}
}

func New(db *sqlx.DB, session *discordgo.Session) *Scheduler {
	return &Scheduler{
		DB:      db,
		Session: session,
		Scraper: scraper.New(),
		Stop:    make(chan struct{}),
	}
}

func (s *Scheduler) Start(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("Scheduler iniciado (intervalo: %v)", interval)

	for {
		select {
		case <-ticker.C:
			s.runScrape()
		case <-s.Stop:
			log.Println("Scheduler parado")
			return
		}
	}
}

func (s *Scheduler) runScrape() {
	products, err := database.GetActiveProducts(s.DB)
	if err != nil {
		log.Printf("[scheduler] erro ao buscar produtos: %v", err)
		return
	}

	if len(products) == 0 {
		return
	}

	log.Printf("[scheduler] raspando %d produtos...", len(products))

	for _, p := range products {
		result, err := s.Scraper.Scrape(p.URL)
		if err != nil {
			log.Printf("[scheduler] erro ao raspar %s: %v", p.URL, err)
			continue
		}
		if result == nil || result.Price == 0 {
			continue
		}

		record := database.PriceRecord{
			ProductID: p.ID,
			Price:     result.Price,
			Currency:  result.Currency,
		}
		if err := database.InsertPrice(s.DB, record); err != nil {
			log.Printf("[scheduler] erro ao salvar preco: %v", err)
			continue
		}

		if err := database.UpdateProductPrice(s.DB, p.ID, result.Price); err != nil {
			log.Printf("[scheduler] erro ao atualizar preco: %v", err)
		}

		if p.NotifyEnabled && p.NotifyPrice > 0 && result.Price <= p.NotifyPrice {
			s.sendAlert(p, result.Price)
		}

		time.Sleep(2 * time.Second)
	}
}

func (s *Scheduler) sendAlert(p database.TrackedProduct, currentPrice float64) {
	msg := fmt.Sprintf(
		"🔔 **ALERTA DE PRECO!**\n\n"+
			"**%s**\n"+
			"💰 Preco atual: **R$ %.2f**\n"+
			"🎯 Preco desejado: **R$ %.2f**\n"+
			"📉 Diferenca: **R$ %.2f**\n\n"+
			"🔗 %s",
		p.ProductName, currentPrice, p.NotifyPrice,
		p.NotifyPrice-currentPrice, p.URL,
	)

	if _, err := s.Session.ChannelMessageSend(p.ChannelID, msg); err != nil {
		log.Printf("[scheduler] erro ao enviar alerta: %v", err)
	}
}
