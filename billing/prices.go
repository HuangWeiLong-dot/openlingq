package billing

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/cache"

	"app/services"
)

// Price is what a plan costs, as Stripe has it: Amount is in the currency's
// smallest unit (cents for EUR), and Currency is an ISO code such as EUR.
type Price struct {
	Amount   int64  `json:"amount"`
	Currency string `json:"currency"`
}

// Prices returns the Cloud plan's prices by billing interval, read from
// Stripe and cached for an hour, so a price changed in Stripe shows up
// without a deploy.
func Prices(ctx context.Context) (map[string]Price, error) {
	stripe := services.From(ctx).Stripe
	if !stripe.Enabled() {
		return nil, ErrDisabled
	}

	prices := map[string]Price{}
	for interval, id := range stripe.Prices {
		price, err := cache.Remember(ctx, "stripe:price:"+id, time.Hour, func(ctx context.Context) (Price, error) {
			res, err := stripe.API.Get(ctx, "/prices/"+id)
			if err != nil {
				return Price{}, err
			}
			price, err := res.JSON[struct {
				UnitAmount int64  `json:"unit_amount"`
				Currency   string `json:"currency"`
			}]()

			return Price{Amount: price.UnitAmount, Currency: strings.ToUpper(price.Currency)}, err
		})
		if err != nil {
			return nil, err
		}
		prices[interval] = price
	}

	return prices, nil
}
