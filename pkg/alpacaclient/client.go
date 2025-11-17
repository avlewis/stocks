package alpacaclient

import (
	"os"

	"github.com/alpacahq/alpaca-trade-api-go/v3/alpaca"
)

type Client struct {
	*alpaca.Client
}

func New() *Client {
	return &Client{
		Client: alpaca.NewClient(alpaca.ClientOpts{
			BaseURL:   os.Getenv("APCA_API_BASE_URL"),
			APIKey:    os.Getenv("APCA_API_KEY_ID"),
			APISecret: os.Getenv("APCA_API_SECRET_KEY"),
		}),
	}
}

func (c *Client) GetBuyingPower() (string, error) {
	account, err := c.GetAccount()
	if err != nil {
		return "", err
	}
	return account.BuyingPower.String(), nil
}
