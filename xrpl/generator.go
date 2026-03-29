package xrpl

import (
	"log"
	"math/rand"
	"strconv"
	"time"

	"ripple-poc/ui"
)

type GeneratorConfig struct {
	Secret        string
	Destinations  []string
	Interval      time.Duration
	MaxConcurrent int
}

func StartGenerator(cfg GeneratorConfig) {

	sem := make(chan struct{}, cfg.MaxConcurrent)

	go func() {
		for {
			sem <- struct{}{}

			go func() {
				defer func() { <-sem }()

				runTransaction(cfg)
			}()

			time.Sleep(cfg.Interval)
		}
	}()
}

func runTransaction(cfg GeneratorConfig) {

	start := time.Now()

	dest := cfg.Destinations[rand.Intn(len(cfg.Destinations))]

	amount := rand.Intn(900000) + 100000 // entre 0.1 e 0.9 XRP
	amountStr := strconv.Itoa(amount)

	fee, err := GetNetworkFee()
	if err != nil {
		log.Println("fee error:", err)
		return
	}

	txBlob, hash, err := SignTransaction(
		cfg.Secret,
		dest,
		fee,
		amountStr,
	)
	if err != nil {
		log.Println("sign error:", err)
		return
	}

	SetSubmitted(hash)

	// 📡 submitted
	ui.Broadcast(ui.TxMetric{
		Hash:      hash,
		Status:    "submitted",
		LatencyMs: 0,
		Fee:       fee,
	})

	go ListenTx(hash, start)

	_, err = SubmitTransaction(txBlob)
	if err != nil {
		log.Println("submit error:", err)
		return
	}

	go func() {
		latency := time.Since(start).Milliseconds()

		ui.Broadcast(ui.TxMetric{
			Hash:      hash,
			Status:    "validated",
			LatencyMs: float64(latency),
			Fee:       fee,
		})
	}()
}
