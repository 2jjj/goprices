package scraper

import (
	"log"
	"regexp"
	"strconv"
	"strings"

	"github.com/gocolly/colly/v2"
)

type Scraper struct {
	collector *colly.Collector
}

type ScrapeResult struct {
	Name     string
	Price    float64
	Currency string
}

func New() *Scraper {
	c := colly.NewCollector(
		colly.AllowedDomains(
			"www.amazon.com.br", "amazon.com.br",
			"www.amazon.com", "amazon.com",
		),
		colly.UserAgent("Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/125.0.0.0 Safari/537.36"),
	)

	return &Scraper{collector: c}
}

func parsePrice(raw string) float64 {
	raw = strings.TrimSpace(raw)

	re := regexp.MustCompile(`R\$\s*`)
	clean := re.ReplaceAllString(raw, "")

	clean = strings.ReplaceAll(clean, ".", "")
	clean = strings.ReplaceAll(clean, ",", ".")

	clean = strings.TrimSpace(clean)

	val, err := strconv.ParseFloat(clean, 64)
	if err != nil {
		log.Printf("erro ao parsear preco '%s': %v", raw, err)
		return 0
	}
	return val
}

func (s *Scraper) ScrapeAmazon(url string) (*ScrapeResult, error) {
	result := &ScrapeResult{
		Currency: "BRL",
	}

	s.collector.OnHTML("#productTitle", func(e *colly.HTMLElement) {
		result.Name = strings.TrimSpace(e.Text)
	})

	s.collector.OnHTML("span.a-price-whole", func(e *colly.HTMLElement) {
		if result.Price == 0 {
			whole := strings.TrimSpace(e.Text)
			whole = strings.TrimRight(whole, ".")

			fraction := e.DOM.Next()
			decimal := "00"
			if fraction.Length() > 0 {
				text := strings.TrimSpace(fraction.Text())
				if text != "" {
					decimal = text
				}
			}

			rawPrice := whole + "," + decimal
			result.Price = parsePrice(rawPrice)
		}
	})

	s.collector.OnHTML("#priceblock_ourprice", func(e *colly.HTMLElement) {
		if result.Price == 0 {
			result.Price = parsePrice(e.Text)
		}
	})

	s.collector.OnHTML("#priceblock_dealprice", func(e *colly.HTMLElement) {
		if result.Price == 0 {
			result.Price = parsePrice(e.Text)
		}
	})

	s.collector.OnHTML("span.a-price > span.a-offscreen", func(e *colly.HTMLElement) {
		if result.Price == 0 {
			result.Price = parsePrice(e.Text)
		}
	})

	if err := s.collector.Visit(url); err != nil {
		return nil, err
	}
	s.collector.Wait()

	return result, nil
}

func DetectSite(url string) string {
	switch {
	case strings.Contains(url, "amazon"):
		return "amazon"
	case strings.Contains(url, "mercadolivre") || strings.Contains(url, "mercadopago"):
		return "mercadolivre"
	case strings.Contains(url, "magazineluiza") || strings.Contains(url, "magalu"):
		return "magazine"
	case strings.Contains(url, "aliexpress"):
		return "aliexpress"
	default:
		return "unknown"
	}
}

func (s *Scraper) Scrape(url string) (*ScrapeResult, error) {
	site := DetectSite(url)
	switch site {
	case "amazon":
		return s.ScrapeAmazon(url)
	// TODO: implementar ml e magazine luiza
	default:
		return nil, nil
	}
}
