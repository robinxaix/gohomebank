package report

import (
	"fmt"
	"math"
	"strconv"

	"github.com/robinxaix/gohomebank/internal/model"
	"github.com/robinxaix/gohomebank/internal/money"
)

func AmountToBaseCurrency(book *model.Book, amount money.Amount, currencyID int) (money.Amount, error) {
	if book == nil {
		return money.Amount{}, fmt.Errorf("book is nil")
	}

	baseCurrency, ok := currencyByID(book.Currencies, book.BaseCurrencyID)
	if !ok {
		return money.Amount{}, fmt.Errorf("base currency %d not found", book.BaseCurrencyID)
	}
	if currencyID == book.BaseCurrencyID {
		return rescaleAmount(amount, baseCurrency.FractionDigits), nil
	}

	currency, ok := currencyByID(book.Currencies, currencyID)
	if !ok {
		return money.Amount{}, fmt.Errorf("currency %d not found", currencyID)
	}
	rate, err := strconv.ParseFloat(currency.Rate, 64)
	if err != nil || rate == 0 {
		return money.Amount{}, fmt.Errorf("currency %d has invalid base rate %q", currencyID, currency.Rate)
	}

	sourceValue := amountAsFloat(amount)
	baseValue := sourceValue / rate
	baseMinor := int64(math.Round(baseValue * pow10Float(baseCurrency.FractionDigits)))
	return money.NewMinorUnits(baseMinor, baseCurrency.FractionDigits), nil
}

func AmountToCurrency(book *model.Book, amount money.Amount, sourceCurrencyID int, targetCurrencyID int) (money.Amount, error) {
	if book == nil {
		return money.Amount{}, fmt.Errorf("book is nil")
	}

	targetCurrency, ok := currencyByID(book.Currencies, targetCurrencyID)
	if !ok {
		return money.Amount{}, fmt.Errorf("target currency %d not found", targetCurrencyID)
	}

	baseAmount, err := AmountToBaseCurrency(book, amount, sourceCurrencyID)
	if err != nil {
		return money.Amount{}, err
	}
	if targetCurrencyID == book.BaseCurrencyID {
		return rescaleAmount(baseAmount, targetCurrency.FractionDigits), nil
	}

	rate, err := strconv.ParseFloat(targetCurrency.Rate, 64)
	if err != nil || rate == 0 {
		return money.Amount{}, fmt.Errorf("target currency %d has invalid base rate %q", targetCurrencyID, targetCurrency.Rate)
	}

	targetValue := amountAsFloat(baseAmount) * rate
	targetMinor := int64(math.Round(targetValue * pow10Float(targetCurrency.FractionDigits)))
	return money.NewMinorUnits(targetMinor, targetCurrency.FractionDigits), nil
}

func currencyByID(currencies []model.Currency, currencyID int) (model.Currency, bool) {
	for _, currency := range currencies {
		if currency.Key == currencyID {
			return currency, true
		}
	}
	return model.Currency{}, false
}

func rescaleAmount(amount money.Amount, scale int) money.Amount {
	if amount.Scale() == scale {
		return amount
	}
	value := amountAsFloat(amount)
	return money.NewMinorUnits(int64(math.Round(value*pow10Float(scale))), scale)
}

func pow10Float(scale int) float64 {
	factor := float64(1)
	for i := 0; i < scale; i++ {
		factor *= 10
	}
	return factor
}
