package utils

import "github.com/shopspring/decimal"

func RequiredMarginCalculation(contractSize, lotSize, price, leverage decimal.Decimal) decimal.Decimal {
	if leverage.Cmp(decimal.Zero) == 0 {
		return decimal.Zero
	}
	return contractSize.Mul(lotSize).Mul(price).Div(leverage)
}

func ReleasedUsedMarginCalculation(lotSize, usedMargin decimal.Decimal) decimal.Decimal {
	return usedMargin.Div(lotSize)
}

func ProfitLossCalculation(entryPrice, currentPrice, contractSize, lotSize decimal.Decimal, side int) decimal.Decimal {
	if side > 0 {
		// Long position: profit = (current - entry) * lotSize * contractSize
		return currentPrice.Sub(entryPrice).Mul(lotSize).Mul(contractSize)
	} else {
		// Short position: profit = (entry - current) * lotSize * contractSize
		return entryPrice.Sub(currentPrice).Mul(lotSize).Mul(contractSize)
	}
}
