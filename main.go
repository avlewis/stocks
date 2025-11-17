package main

import (
	"fmt"
	"os"

	"stocks/internal/views"
	"stocks/pkg/alpacaclient"

	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
	"github.com/alpacahq/alpaca-trade-api-go/v3/marketdata"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/joho/godotenv"
	"github.com/shopspring/decimal"
)


type item struct {
	title, desc string
}

func (i item) Title() string       { return i.title }
func (i item) Description() string { return i.desc }
func (i item) FilterValue() string { return i.title }

type positionItem struct {
	position alpaca.Position
}

func (p positionItem) Title() string {
	return p.position.Symbol
}
func (p positionItem) Description() string {
	return fmt.Sprintf("%s shares @ %s (P/L: %s)", p.position.Qty, p.position.AvgEntryPrice, p.position.UnrealizedPL)
}
func (p positionItem) FilterValue() string { return p.position.Symbol }

type viewState int

const (
	menuView viewState = iota
	balanceView
	positionView
	quoteView
	orderView
	sellView
	newsView
)

type model struct {
	client          *alpacaclient.Client
	account         *alpaca.Account
	list            list.Model
	chart           views.Chart
	positionList    list.Model
	accountTable    table.Model
	quoteTable      table.Model
	newsList        list.Model
	state           viewState
	positions       []alpaca.Position
	textInput       textinput.Model
	qtyInput        textinput.Model
	quote           *marketdata.Quote
	quoteSymbol     string
	order           *alpaca.Order
	news            []marketdata.News
	err             error
}

type newsItem struct {
	article marketdata.News
}

func (n newsItem) Title() string       { return n.article.Headline }
func (n newsItem) Description() string { return n.article.Summary }
func (n newsItem) FilterValue() string { return n.article.Headline }

type accountMsg *alpaca.Account
type quoteMsg *marketdata.Quote
type orderMsg *alpaca.Order
type newsMsg []marketdata.News
type errMsg error

func initModel(client *alpacaclient.Client) model {
	items := []list.Item{
		item{title: "View Account Balance", desc: "Check your current buying power and account status"},
		item{title: "View Current Positions", desc: "See your open stock positions"},
		item{title: "Lookup Quote", desc: "Get current price for a stock symbol"},
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Stock Tracker"
	l.SetShowStatusBar(false)
	l.SetFilteringEnabled(false)

	ti := textinput.New()
	ti.Placeholder = "AAPL"
	ti.CharLimit = 10
	ti.Width = 20

	qty := textinput.New()
	qty.Placeholder = "1"
	qty.CharLimit = 10
	qty.Width = 20

	pl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	pl.Title = "Current Positions"
	pl.SetShowStatusBar(false)
	pl.SetFilteringEnabled(false)

	columns := []table.Column{
		{Title: "Field", Width: 20},
		{Title: "Value", Width: 30},
	}
	rows := []table.Row{}
	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(false),
		table.WithHeight(7),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(false)
	s.Selected = s.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(false)
	t.SetStyles(s)

	qtColumns := []table.Column{
		{Title: "Type", Width: 10},
		{Title: "Price", Width: 15},
		{Title: "Size", Width: 10},
	}
	qt := table.New(
		table.WithColumns(qtColumns),
		table.WithRows([]table.Row{}),
		table.WithFocused(false),
		table.WithHeight(4),
	)
	qt.SetStyles(s)

	nl := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	nl.Title = "News"
	nl.SetShowStatusBar(false)
	nl.SetFilteringEnabled(false)

	return model{
		client:          client,
		list:            l,
		positionList:    pl,
		accountTable:    t,
		quoteTable:      qt,
		newsList:        nl,
		state:           menuView,
		textInput:       ti,
		qtyInput:        qty,
	}
}

func (m model) Init() tea.Cmd {
	return m.fetchAccount
}

func (m model) fetchAccount() tea.Msg {
	account, err := m.client.GetAccount()
	if err != nil {
		return errMsg(err)
	}
	return accountMsg(account)
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case accountMsg:
		m.account = msg
		rows := []table.Row{
			{"Account ID", string(m.account.ID)},
			{"Buying Power", m.account.BuyingPower.String()},
			{"Cash", m.account.Cash.String()},
			{"Portfolio Value", m.account.PortfolioValue.String()},
		}
		m.accountTable.SetRows(rows)
		return m, nil

	case quoteMsg:
		m.quote = msg
		spread := m.quote.AskPrice - m.quote.BidPrice
		midPrice := (m.quote.AskPrice + m.quote.BidPrice) / 2
		rows := []table.Row{
			{"Bid", fmt.Sprintf("%.2f", m.quote.BidPrice), fmt.Sprintf("%d", m.quote.BidSize)},
			{"Ask", fmt.Sprintf("%.2f", m.quote.AskPrice), fmt.Sprintf("%d", m.quote.AskSize)},
			{"Spread", fmt.Sprintf("%.4f", spread), fmt.Sprintf("%.2f%%", (spread/midPrice)*100)},
		}
		m.quoteTable.SetRows(rows)
		return m, nil

	case orderMsg:
		m.order = msg
		return m, nil

	case errMsg:
		m.err = msg
		return m, nil

	case newsMsg:
		m.news = msg
		items := make([]list.Item, len(msg))
		for i, article := range msg {
			items[i] = newsItem{article: article}
		}
		m.newsList.SetItems(items)
		return m, nil

	case tea.WindowSizeMsg:
		m.list.SetWidth(msg.Width)
		m.list.SetHeight(msg.Height)
		m.positionList.SetWidth(msg.Width)
		m.positionList.SetHeight(msg.Height)
		m.newsList.SetWidth(msg.Width)
		m.newsList.SetHeight(msg.Height)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "q", "esc":
			if m.state != menuView {
				m.state = menuView
				return m, nil
			}
			return m, tea.Quit
		case "enter":
			if m.state == menuView {
				if i, ok := m.list.SelectedItem().(item); ok {
					switch i.title {
					case "View Account Balance":
						m.state = balanceView
						return m, nil

					case "View Current Positions":
						m.state = positionView
						positions, _ := m.client.GetPositions()
						m.positions = positions
						items := make([]list.Item, len(positions))
						for i, p := range positions {
							items[i] = positionItem{position: p}
						}
						m.positionList.SetItems(items)
						return m, nil

					case "Lookup Quote":
						m.state = quoteView
						m.textInput.Focus()
						m.quote = nil
						m.quoteSymbol = ""
						return m, textinput.Blink
					}
				}
			}
			if m.state == quoteView && m.textInput.Value() != "" {
				symbol := m.textInput.Value()
				m.quoteSymbol = symbol
				return m, func() tea.Msg {
					mdClient := marketdata.NewClient(marketdata.ClientOpts{})
					quote, err := mdClient.GetLatestQuote(symbol, marketdata.GetLatestQuoteRequest{})
					if err != nil {
						return errMsg(err)
					}
					return quoteMsg(quote)
				}
			}
			if m.state == orderView && m.qtyInput.Value() != "" {
				qty, err := decimal.NewFromString(m.qtyInput.Value())
				if err != nil {
					m.err = err
					return m, nil
				}
				symbol := m.quoteSymbol
				return m, func() tea.Msg {
					order, err := m.client.PlaceOrder(alpaca.PlaceOrderRequest{
						Symbol:      symbol,
						Qty:         &qty,
						Side:        alpaca.Buy,
						Type:        alpaca.Market,
						TimeInForce: alpaca.Day,
					})
					if err != nil {
						return errMsg(err)
					}
					return orderMsg(order)
				}
			}
			if m.state == sellView && m.qtyInput.Value() != "" && len(m.positions) > 0 {
				qty, err := decimal.NewFromString(m.qtyInput.Value())
				if err != nil {
					m.err = err
					return m, nil
				}
				if pi, ok := m.positionList.SelectedItem().(positionItem); ok {
					symbol := pi.position.Symbol
					return m, func() tea.Msg {
						order, err := m.client.PlaceOrder(alpaca.PlaceOrderRequest{
							Symbol:      symbol,
							Qty:         &qty,
							Side:        alpaca.Sell,
							Type:        alpaca.Market,
							TimeInForce: alpaca.Day,
						})
						if err != nil {
							return errMsg(err)
						}
						return orderMsg(order)
					}
				}
			}
			if m.state == positionView {
				if _, ok := m.positionList.SelectedItem().(positionItem); ok {
					m.state = sellView
					m.qtyInput.Focus()
					m.order = nil
					if pi, ok := m.positionList.SelectedItem().(positionItem); ok {
						m.qtyInput.SetValue(pi.position.Qty.String())
					}
					return m, textinput.Blink
				}
			}

		case "b":
			if m.state == quoteView && m.quote != nil {
				m.state = orderView
				m.qtyInput.Focus()
				m.order = nil
				return m, textinput.Blink
			}

		case "n":
			if m.state == quoteView && m.quote != nil {
				m.state = newsView
				symbol := m.quoteSymbol
				return m, func() tea.Msg {
					mdClient := marketdata.NewClient(marketdata.ClientOpts{})
					news, err := mdClient.GetNews(marketdata.GetNewsRequest{
						Symbols: []string{symbol},
					})
					if err != nil {
						return errMsg(err)
					}
					return newsMsg(news)
				}
			}

		case "s":
			if m.state == positionView && len(m.positions) > 0 {
				if _, ok := m.positionList.SelectedItem().(positionItem); ok {
					m.state = sellView
					m.qtyInput.Focus()
					m.order = nil
					if pi, ok := m.positionList.SelectedItem().(positionItem); ok {
						m.qtyInput.SetValue(pi.position.Qty.String())
					}
					return m, textinput.Blink
				}
			}
		}
	}

	if m.state == quoteView {
		var cmd tea.Cmd
		m.textInput, cmd = m.textInput.Update(msg)
		return m, cmd
	}

	if m.state == orderView || m.state == sellView {
		var cmd tea.Cmd
		m.qtyInput, cmd = m.qtyInput.Update(msg)
		return m, cmd
	}

	if m.state == positionView {
		var cmd tea.Cmd
		m.positionList, cmd = m.positionList.Update(msg)
		return m, cmd
	}

	if m.state == newsView {
		var cmd tea.Cmd
		m.newsList, cmd = m.newsList.Update(msg)
		return m, cmd
	}

	var cmd tea.Cmd
	m.list, cmd = m.list.Update(msg)
	return m, cmd
}

func (m model) View() string {
	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nPress q to quit", m.err)
	}

	if m.account == nil {
		return "Loading account..."
	}

	switch m.state {
	case balanceView:
		s := "Account Balance\n\n"
		s += m.accountTable.View()
		s += "\n\nPress q or esc to go back"
		return s
	case positionView:
		return m.positionList.View()
	case quoteView:
		titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("205"))
		labelStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))

		s := titleStyle.Render("Lookup Quote") + "\n\n"
		s += labelStyle.Render("Symbol: ") + m.textInput.View() + "\n\n"
		if m.quote != nil {
			symbolStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86"))
			s += symbolStyle.Render(m.quoteSymbol) + "\n\n"
			s += m.quoteTable.View() + "\n"
			infoStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("243"))
			s += infoStyle.Render(fmt.Sprintf("Exchange: Bid=%s Ask=%s | Tape: %s", m.quote.BidExchange, m.quote.AskExchange, m.quote.Tape)) + "\n"
			s += infoStyle.Render(fmt.Sprintf("Timestamp: %s", m.quote.Timestamp.Format("2006-01-02 15:04:05 MST"))) + "\n"
			s += "\n" + labelStyle.Render("Press b to buy, n for news, enter to lookup another, q or esc to go back")
		} else {
			s += "\n" + labelStyle.Render("Press enter to lookup, q or esc to go back")
		}
		return s
	case newsView:
		return m.newsList.View()
	case orderView:
		s := fmt.Sprintf("Buy %s\n\n", m.quoteSymbol)
		if m.quote != nil {
			s += fmt.Sprintf("Current Ask: %.2f\n\n", m.quote.AskPrice)
		}
		s += "Quantity: " + m.qtyInput.View() + "\n\n"
		if m.order != nil {
			s += fmt.Sprintf("Order placed! ID: %s\n", m.order.ID)
			s += fmt.Sprintf("Status: %s\n", m.order.Status)
		}
		s += "\nPress enter to place order, q or esc to go back"
		return s
	case sellView:
		if pi, ok := m.positionList.SelectedItem().(positionItem); ok {
			pos := pi.position
			s := fmt.Sprintf("Sell %s\n\n", pos.Symbol)
			s += fmt.Sprintf("Current Position: %s shares\n", pos.Qty)
			s += fmt.Sprintf("Avg Entry: %s\n", pos.AvgEntryPrice)
			s += fmt.Sprintf("Unrealized P/L: %s\n\n", pos.UnrealizedPL)
			s += "Quantity to sell: " + m.qtyInput.View() + "\n\n"
			if m.order != nil {
				s += fmt.Sprintf("Order placed! ID: %s\n", m.order.ID)
				s += fmt.Sprintf("Status: %s\n", m.order.Status)
			}
			s += "\nPress enter to place sell order, q or esc to go back"
			return s
		}
		return "No position selected"
	default:
		return m.list.View()
	}
}

func run() error {
	godotenv.Load()
	client := alpacaclient.New()

	p := tea.NewProgram(initModel(client))
	if _, err := p.Run(); err != nil {
		fmt.Printf("Alas, there's been an error: %v", err)
		os.Exit(1)
	}
	return nil
}

func main() {

	run()

}