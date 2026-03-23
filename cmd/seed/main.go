package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"centroid-pricing/internal/database"
	"centroid-pricing/internal/models"

	"github.com/shopspring/decimal"
)

// parseInt helper function
func parseInt(s string, def int) int {
	if s == "" {
		return def
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return def
	}
	return v
}

// parseDecimal helper function
func parseDecimal(s string, def decimal.Decimal) decimal.Decimal {
	if s == "" {
		return def
	}
	v, err := decimal.NewFromString(s)
	if err != nil {
		return def
	}
	return v
}

// ptrString helper function
func ptrString(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}

// ptrInt helper function
func ptrInt(i int) *int {
	return &i
}

func main() {
	var csvFilePath string
	flag.StringVar(&csvFilePath, "file", "seed_symbols.csv", "Path to the symbols CSV file")
	flag.Parse()

	log.Printf("Starting symbol seeder from CSV: %s\n", csvFilePath)

	// Initialize the DB
	dbService := database.New()
	defer func() {
		if err := dbService.Close(); err != nil {
			log.Printf("Error closing database: %v\n", err)
		}
	}()

	// Read CSV file
	file, err := os.Open(csvFilePath)
	if err != nil {
		log.Fatalf("Failed to open CSV file: %v\n", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	// Read header and build index map
	headers, err := reader.Read()
	if err != nil {
		log.Fatalf("Failed to read CSV headers: %v\n", err)
	}

	headerMap := make(map[string]int)
	for i, colName := range headers {
		headerMap[strings.TrimSpace(colName)] = i
	}

	// Read records
	records, err := reader.ReadAll()
	if err != nil {
		log.Fatalf("Failed to read CSV records: %v\n", err)
	}

	var symbols []models.SymbolSeed

	for i, record := range records {
		var sym models.SymbolSeed

		// Helper to extract column by name if exists
		getCol := func(colName string) string {
			idx, exists := headerMap[colName]
			if exists && idx < len(record) {
				return strings.TrimSpace(record[idx])
			}
			return ""
		}

		sym.Symbol = getCol("symbol")
		if sym.Symbol == "" {
			log.Printf("Skipping row %d: missing symbol\n", i+2)
			continue
		}

		catID := parseInt(getCol("category_id"), 0)
		if catID > 0 {
			sym.CategoryID = ptrInt(catID)
		}

		desc := getCol("description")
		sym.Description = ptrString(desc)
		sym.ContractSize = parseInt(getCol("contract_size"), 100000)
		sym.Digit = parseInt(getCol("digit"), 5)

		quoteCcy := getCol("quote_ccy")
		sym.QuoteCcy = ptrString(quoteCcy)

		sym.MinLot = parseDecimal(getCol("min_lot"), decimal.RequireFromString("0.01"))
		sym.MaxLot = parseDecimal(getCol("max_lot"), decimal.RequireFromString("30.00"))
		sym.LotStep = parseDecimal(getCol("lot_step"), decimal.RequireFromString("0.01"))

		tradingHours := getCol("trading_hours")
		if tradingHours == "" {
			tradingHours = "00:00 - 23:59"
		}
		sym.TradingHours = ptrString(tradingHours)

		// Validate using the method available in models.SymbolSeed
		if err := sym.Validate(); err != nil {
			log.Printf("Skipping row %d for symbol %s: validation failed: %v\n", i+2, sym.Symbol, err)
			continue
		}

		symbols = append(symbols, sym)
	}

	if len(symbols) == 0 {
		log.Println("No valid symbols found in CSV. Exiting.")
		return
	}

	// Because AddSymbolToCategory expects all symbols to belong to potentially the same category
	// or it processes them based on symbol.CategoryID.
	// We'll iterate through and add them one by one if they don't share the same category id,
	// or pass them all if AddSymbolToCategory handles a slice properly as per its implementation.
	// Checking the implementation, AddSymbolToCategory iterates over the slice and inserts symbol.CategoryID.
	// So we can pass the entire slice.

	log.Printf("Attempting to seed %d symbols...\n", len(symbols))

	err = dbService.InsertSymbols(symbols)
	if err != nil {
		log.Fatalf("Failed to seed symbols: %v\n", err)
	}

	fmt.Printf("Successfully seeded %d symbols to the database.\n", len(symbols))
}
