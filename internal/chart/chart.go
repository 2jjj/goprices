package chart

import (
	"bytes"
	"fmt"
	"time"

	"github.com/wcharczuk/go-chart/v2"
	"github.com/wcharczuk/go-chart/v2/drawing"
)

func GeneratePriceChart(productName string, prices []float64, dates []time.Time) ([]byte, error) {
	if len(prices) == 0 {
		return nil, fmt.Errorf("sem dados de preco para gerar grafico")
	}

	if len(prices) == 1 {
		dates = append(dates, dates[0])
		prices = append(prices, prices[0])
	}

	ticks := make([]chart.Tick, len(dates))
	for i, d := range dates {
		ticks[i] = chart.Tick{
			Value: float64(i),
			Label: d.Format("02/01 15:04"),
		}
	}

	if len(ticks) > 12 {
		step := len(ticks) / 12
		filtered := make([]chart.Tick, 0)
		for i, t := range ticks {
			if i%step == 0 || i == len(ticks)-1 {
				filtered = append(filtered, t)
			}
		}
		ticks = filtered
	}

	yValues := make([]float64, len(prices))
	minPrice := prices[0]
	maxPrice := prices[0]
	for i, p := range prices {
		yValues[i] = p
		if p < minPrice {
			minPrice = p
		}
		if p > maxPrice {
			maxPrice = p
		}
	}

	// margem pros labels nao ficarem grudados na linha
	padding := (maxPrice - minPrice) * 0.15
	if padding < 5 {
		padding = 5
	}

	graph := chart.Chart{
		Title: fmt.Sprintf("Historico de Preco\n%s", productName),
		TitleStyle: chart.Style{
			FontSize: 12,
		},
		XAxis: chart.XAxis{
			Name:  "Data",
			Ticks: ticks,
			Style: chart.Style{FontSize: 8},
		},
		YAxis: chart.YAxis{
			Name: "Preco (R$)",
			Range: &chart.ContinuousRange{
				Min: minPrice - padding,
				Max: maxPrice + padding,
			},
			NameStyle: chart.Style{FontSize: 10},
			ValueFormatter: func(v interface{}) string {
				val, ok := v.(float64)
				if !ok {
					return fmt.Sprintf("%v", v)
				}
				return fmt.Sprintf("R$ %.2f", val)
			},
			Style: chart.Style{FontSize: 9},
		},
		Series: []chart.Series{
			chart.ContinuousSeries{
				Name:    "Preco",
				XValues: chart.LinearRange(0, float64(len(yValues)-1)),
				YValues: yValues,
				Style: chart.Style{
					StrokeColor: drawing.ColorFromHex("#4287f5"),
					StrokeWidth: 2,
					FillColor:   drawing.ColorFromHex("#4287f5").WithAlpha(50),
				},
			},
		},
	}

	if len(yValues) >= 2 {
		graph.Elements = []chart.Renderable{
			chart.Legend(&graph),
		}
	}

	buf := &bytes.Buffer{}
	if err := graph.Render(chart.PNG, buf); err != nil {
		return nil, fmt.Errorf("erro ao renderizar grafico: %w", err)
	}

	return buf.Bytes(), nil
}
