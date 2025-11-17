package views

import (
	"time"
	tslc "github.com/NimbleMarkets/ntcharts/linechart/timeserieslinechart"
)

type Chart struct {
	model *tslc.Model
}

type ChartOpts struct {
	Width  int
	Height int
}

func NewChart(opts *ChartOpts, tslcOpts ...tslc.Option) *tslc.Model {
	width := 30
	height := 12

	if opts != nil {
		if opts.Width > 0 {
			width = opts.Width
		}
		if opts.Height > 0 {
			height = opts.Height
		}
	}

	chart := tslc.New(width, height, tslcOpts...)
	return &chart
}

func (c Chart) StockChart(data []float64) *tslc.Model {

	for i, v := range data {
		date := time.Now().Add(time.Hour * time.Duration(24*i))
		c.model.Push(tslc.TimePoint{date, v})
	}

	return c.model

}

