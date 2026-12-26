package whatsapp

import (
	"context"
	"errors"
	"net/http"
	"net/url"
)

// ErrNoBusinessPortfolio is an answer about a Messaging account that names no owning business
// portfolio.
var ErrNoBusinessPortfolio = errors.New("whatsapp: the answer names no business portfolio")

// BusinessPortfolioID reads the id of the business portfolio that owns a Messaging account. A
// person's business-scoped user id is valid within one portfolio. It returns
// ErrNoBusinessPortfolio when Meta names no owner.
func (c *Client) BusinessPortfolioID(ctx context.Context, token, businessAccountID string) (string, error) {
	var answer struct {
		Owner struct {
			ID string `json:"id"`
		} `json:"owner_business_info"`
	}
	err := c.do(ctx, call{
		method: http.MethodGet, token: token, id: businessAccountID,
		query: url.Values{fieldsParam: {"owner_business_info"}},
	}, &answer)
	if err != nil {
		return "", err
	}
	if answer.Owner.ID == "" {
		return "", ErrNoBusinessPortfolio
	}
	return answer.Owner.ID, nil
}
