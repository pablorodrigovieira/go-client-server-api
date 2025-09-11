package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"time"
)

type CotacaoResponse struct {
	Bid string `json:"bid"`
}

func main() {
	fetchAndSaveCotacao()
}

func fetchAndSaveCotacao() {
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "http://localhost:8080/cotacao", nil)
	if err != nil {
		log.Printf("Error creating request: %v", err)
		return
	}

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			log.Println("Timeout: server took longer than 300ms")
		} else {
			log.Printf("HTTP request error: %v", err)
		}
		return
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		log.Printf("Unexpected status code: %d", res.StatusCode)
		return
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		log.Printf("Error reading response body: %v", err)
		return
	}

	var cotacao CotacaoResponse
	if err := json.Unmarshal(body, &cotacao); err != nil {
		log.Printf("Error unmarshalling JSON: %v", err)
		return
	}

	file, err := os.Create("cotacao.txt")
	if err != nil {
		log.Printf("Error creating file: %v", err)
		return
	}
	defer file.Close()

	size, err := file.WriteString(fmt.Sprintf("Dólar: %s", cotacao.Bid))
	if err != nil {
		log.Printf("Error writing to file: %v", err)
		return
	}

	log.Printf("File written successfully. Size: %d bytes", size)
}
