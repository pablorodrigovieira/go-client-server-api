package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

type APIResponse struct {
	USDBRL Cotacao `json:"USDBRL"`
}

type CotacaoResponse struct {
	Bid string `json:"bid"`
}

type Cotacao struct {
	VarBid     string `json:"varBid"`
	Code       string `json:"code"`
	Codein     string `json:"codein"`
	Name       string `json:"name"`
	High       string `json:"high"`
	Low        string `json:"low"`
	PctChange  string `json:"pctChange"`
	Bid        string `json:"bid"`
	Ask        string `json:"ask"`
	Timestamp  string `json:"timestamp"`
	CreateDate string `json:"create_date"`
}

func main() {
	db, err := initDB("cotacoes.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	http.HandleFunc("/cotacao", func(w http.ResponseWriter, r *http.Request) {
		findQuotationHandler(w, r, db)
	})
	http.ListenAndServe(":8080", nil)
}

func findQuotationHandler(w http.ResponseWriter, r *http.Request, db *sql.DB) {
	quotation, err := findQuotation()
	if err != nil {
		log.Println(err)
		http.Error(w, "Error finding the quotation", http.StatusInternalServerError)
		return
	}

	rowsAffected, err := insertBid(db, *quotation)
	if err != nil {
		log.Printf("Error saving BID: %v", err)
		http.Error(w, "Failed to save BID", http.StatusInternalServerError)
		return
	}
	if rowsAffected == 0 {
		log.Println("No rows affected when saving BID")
		http.Error(w, "Failed to save BID", http.StatusInternalServerError)
		return
	}

	resp := CotacaoResponse{Bid: quotation.Bid}
	w.Header().Set("Content-Type", "application/json")
	err = json.NewEncoder(w).Encode(resp)
	if err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
		http.Error(w, "Failed to encode JSON response", http.StatusInternalServerError)
		return
	}
}

func findQuotation() (*Cotacao, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://economia.awesomeapi.com.br/json/last/USD-BRL", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to build request: %w", err)
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Timeout: API took more than 200ms")
		} else {
			log.Printf("API error: %v", err)
		}
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	var apiResponse APIResponse
	err = json.Unmarshal(body, &apiResponse)
	if err != nil {
		return nil, err
	}

	return &apiResponse.USDBRL, nil
}

func initDB(dbPath string) (*sql.DB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	// Create table (if not exists)
	createTable := `
	CREATE TABLE IF NOT EXISTS cotacoes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		code TEXT,
		codein TEXT,
		name TEXT,
		high TEXT,
		low TEXT,
		var_bid TEXT,
		pct_change TEXT,
		bid TEXT,
		ask TEXT,
		timestamp TEXT,
		created_at DATETIME DEFAULT CURRENT_TIMESTAMP
	);`
	_, err = db.ExecContext(ctx, createTable)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, fmt.Errorf("timeout: creating table took longer than 10ms")
		}
		return nil, fmt.Errorf("error creating table: %w", err)
	}

	return db, nil
}

func insertBid(db *sql.DB, c Cotacao) (int64, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	res, err := db.ExecContext(ctx, `
		INSERT INTO cotacoes (code, codein, name, high, low, var_bid, pct_change, bid, ask, timestamp)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		c.Code, c.Codein, c.Name, c.High, c.Low, c.VarBid, c.PctChange, c.Bid, c.Ask, c.Timestamp,
	)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Timeout: saving the BID took longer than 10ms")
		} else {
			log.Printf("Error while saving the BID: %v", err)
		}
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		log.Printf("Error checking affected rows: %v", err)
		return 0, err
	}
	return rowsAffected, nil
}
