package main

import (
	"fmt"
	"log"
	"time"

	"ripple-poc/ui"
	"ripple-poc/xrpl"

	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

func main() {

	// 🔐 CONFIG
	secret := "sEdTLsdUskJuUCNBkPeLGVGoF2K8Ros"

	destinations := []string{
		"rsyXeQQLBK8uubfbMHtzyws2eGhCE6LHbj",
		"rN7n7otQDd6FczFgLdSqtcsAUxDkw6fzRH",
	}

	// 🌐 dashboard
	go ui.StartServer()

	// 🔐 wallet (só pra info)
	w, err := wallet.FromSecret(secret)
	if err != nil {
		log.Fatal(err)
	}
	account := w.ClassicAddress.String()

	// 💰 fee (preview)
	feeEstimate, err := xrpl.GetNetworkFee()
	if err != nil {
		log.Fatal(err)
	}

	// 📊 saldo inicial
	balance, _ := xrpl.GetAccountBalance(account)

	fmt.Println("========================================")
	fmt.Println("🚀 XRPL Load Generator iniciado")
	fmt.Println("Account:", account)
	fmt.Println("Saldo:", balance)
	fmt.Println("Fee atual:", feeEstimate)
	fmt.Println("========================================")

	// 🚀 START DO GERADOR
	xrpl.StartGenerator(xrpl.GeneratorConfig{
		Secret:        secret,
		Destinations:  destinations,
		Interval:      1 * time.Millisecond, // frequência
		MaxConcurrent: 25,                      // paralelismo
	})

	fmt.Println("🌐 Dashboard ativo em http://localhost:8080")

	// 🔒 mantém vivo
	select {}
}
