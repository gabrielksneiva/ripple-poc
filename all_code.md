# ripple-poc - Código completo do projeto

## main.go

```go
package main

import (
	"fmt"
	"log"

	"ripple-poc/ui"
	"ripple-poc/xrpl"

	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

func main() {

	// 🔐 CONFIG (POC)
	secret := "sEdTLsdUskJuUCNBkPeLGVGoF2K8Ros"
	destination := "rsyXeQQLBK8uubfbMHtzyws2eGhCE6LHbj"
	amount := "1000000" // 1 XRP em drops

	// 🌐 dashboard
	go ui.StartServer()

	// 🔐 wallet
	w, err := wallet.FromSecret(secret)
	if err != nil {
		log.Fatal(err)
	}
	account := w.ClassicAddress.String()

	// 💰 fee
	feeEstimate, err := xrpl.GetNetworkFee()
	if err != nil {
		log.Fatal(err)
	}

	// 📊 saldos antes
	fromBefore, _ := xrpl.GetAccountBalance(account)
	destBefore, _ := xrpl.GetAccountBalance(destination)

	ui.PrintTransactionPreparation(
		account,
		destination,
		amount,
		feeEstimate,
		fromBefore,
		destBefore,
	)

	done := make(chan bool)

	// 🔐 1️⃣ ASSINATURA OFFLINE (correto)
	txBlob, txHash, err := xrpl.SignTransaction(
		secret,
		destination,
		feeEstimate,
		amount,
	)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("🚀 TX Hash:", txHash)

	// 📊 inicia métrica de latência
	xrpl.SetSubmitted(txHash)

	// 📡 2️⃣ listener realtime
	go xrpl.ListenTx(txHash, account, done)

	// 🚀 3️⃣ submit (envio REAL)
	submitResult, err := xrpl.SubmitTransaction(txBlob)
	if err != nil {
		log.Fatal(err)
	}

	ui.PrintSubmitResult(submitResult)

	// 📡 broadcast status inicial (opcional, mas top)
	ui.Broadcast(ui.TxMetric{
		Hash:   txHash,
		Status: "submitted",
		Fee:    feeEstimate,
	})

	// 🚨 validação
	if submitResult["engine_result"] != "tesSUCCESS" {
		log.Fatalf("❌ TX falhou: %v", submitResult)
	}

	// 🔁 fallback resiliente
	go xrpl.WaitForTx(txHash)

	fmt.Println("⏳ Aguardando validação...")

	<-done

	// 📊 saldos depois
	fromAfter, _ := xrpl.GetAccountBalance(account)
	destAfter, _ := xrpl.GetAccountBalance(destination)

	ui.PrintFinalSummary(
		fromBefore,
		fromAfter,
		destBefore,
		destAfter,
		feeEstimate,
	)

	fmt.Println("🌐 Dashboard ativo em http://localhost:8080")

	select {} // 🔒 mantém server vivo
}

```

## go.mod

```text
module ripple-poc

go 1.25.0

require (
	github.com/Peersyst/xrpl-go v0.1.17
	github.com/gorilla/websocket v1.5.0
)

require (
	github.com/bsv-blockchain/go-sdk v1.2.9 // indirect
	github.com/decred/dcrd/crypto/ripemd160 v1.0.2 // indirect
	github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/ugorji/go/codec v1.2.11 // indirect
	golang.org/x/crypto v0.44.0 // indirect
)

```

## ui/console.go

```go
package ui

import (
	"fmt"
	"strconv"
)

func FormatDropsAsXRP(drops string) string {
	value, err := strconv.ParseUint(drops, 10, 64)
	if err != nil {
		return drops + " drops"
	}

	whole := value / 1000000
	frac := value % 1000000
	return fmt.Sprintf("%d.%06d XRP (%s drops)", whole, frac, drops)
}

func FormatBalanceDelta(before, after string) string {
	b, err1 := strconv.ParseInt(before, 10, 64)
	a, err2 := strconv.ParseInt(after, 10, 64)
	if err1 != nil || err2 != nil {
		return "n/a"
	}

	delta := a - b
	prefix := "+"
	if delta < 0 {
		prefix = "-"
		delta = -delta
	}

	whole := delta / 1000000
	frac := delta % 1000000
	return fmt.Sprintf("%s%d.%06d XRP (%d drops)", prefix, whole, frac, delta)
}

func PrintAccountBalance(title, account, balance string) {
	fmt.Println(title)
	fmt.Printf("  Account: %s\n", account)
	fmt.Printf("  Balance: %s\n", FormatDropsAsXRP(balance))
}

func PrintTransactionPreparation(account, destination, amount, fee, fromBefore, destBefore string) {
	fmt.Println("========================================")
	fmt.Println("📌 Preparando transação")
	fmt.Printf("From:        %s\n", account)
	fmt.Printf("Destination: %s\n", destination)
	fmt.Printf("Amount:      %s\n", FormatDropsAsXRP(amount))
	fmt.Printf("Fee estimate: %s\n", FormatDropsAsXRP(fee))
	fmt.Println("----------------------------------------")
	PrintAccountBalance("Sender before:", account, fromBefore)
	PrintAccountBalance("Destination before:", destination, destBefore)
	fmt.Println("========================================")
}

func PrintSubmitResult(result map[string]interface{}) {
	fmt.Println("📡 Submit result:")
	fmt.Printf("  accepted: %v\n", result["accepted"])
	fmt.Printf("  engine_result: %v\n", result["engine_result"])
	fmt.Printf("  engine_message: %v\n", result["engine_result_message"])
	if txJson, ok := result["tx_json"].(map[string]interface{}); ok {
		fmt.Printf("  tx fee: %v\n", txJson["Fee"])
		fmt.Printf("  tx sequence: %v\n", txJson["Sequence"])
	}
}

func PrintFinalSummary(fromBefore, fromAfter, destBefore, destAfter, fee string) {
	fmt.Println("========================================")
	PrintAccountBalance("Sender after:", "", fromAfter)
	PrintAccountBalance("Destination after:", "", destAfter)
	fmt.Println("----------------------------------------")
	fmt.Printf("Sender delta: %s\n", FormatBalanceDelta(fromBefore, fromAfter))
	fmt.Printf("Destination delta: %s\n", FormatBalanceDelta(destBefore, destAfter))
	fmt.Printf("Fee paid: %s\n", FormatDropsAsXRP(fee))
	fmt.Println("🏁 Finalizado")
}

```

## ui/metrics.go

```go
package ui

import "sync"

type TxMetric struct {
	Hash    string  `json:"hash"`
	Status  string  `json:"status"`
	Latency float64 `json:"latency_ms"`
	Fee     string  `json:"fee"`
}

var (
	subscribers = make(map[chan TxMetric]bool)
	mutex       sync.Mutex
)

func Subscribe() chan TxMetric {
	ch := make(chan TxMetric, 10)

	mutex.Lock()
	subscribers[ch] = true
	mutex.Unlock()

	return ch
}

func Unsubscribe(ch chan TxMetric) {
	mutex.Lock()
	delete(subscribers, ch)
	mutex.Unlock()
	close(ch)
}

func Broadcast(metric TxMetric) {
	mutex.Lock()
	defer mutex.Unlock()

	for ch := range subscribers {
		select {
		case ch <- metric:
		default:
		}
	}
}

```

## ui/server.go

```go
package ui

import (
	"fmt"
	"net/http"
)

func StartServer() {

	http.Handle("/", http.FileServer(http.Dir("./ui/static")))
	http.HandleFunc("/ws", WsHandler)

	fmt.Println("🌐 Dashboard: http://localhost:8080")

	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		panic(err)
	}
}

```

## ui/websocket.go

```go
package ui

import (
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func WsHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}
	defer conn.Close()

	ch := Subscribe()
	defer Unsubscribe(ch)

	for metric := range ch {
		err := conn.WriteJSON(metric)
		if err != nil {
			return
		}
	}
}

```

## xrpl/listen.go

```go
package xrpl

import (
	"encoding/json"
	"log"

	"ripple-poc/ui"

	"github.com/gorilla/websocket"
)

func ListenTx(hash string, account string, done chan bool) {

	conn, _, err := websocket.DefaultDialer.Dial("wss://s.altnet.rippletest.net:51233", nil)
	if err != nil {
		log.Println("WS error:", err)
		done <- true
		return
	}
	defer conn.Close()

	subscribe := map[string]interface{}{
		"command":  "subscribe",
		"accounts": []string{account},
	}

	conn.WriteJSON(subscribe)

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println(err)
			done <- true
			return
		}

		var data map[string]interface{}
		json.Unmarshal(msg, &data)

		tx, ok := data["transaction"].(map[string]interface{})
		if !ok {
			continue
		}

		if tx["hash"] == hash {

			latency := GetLatency(hash)

			// 📡 evento realtime
			ui.Broadcast(ui.TxMetric{
				Hash:    hash,
				Status:  "validated",
				Latency: latency,
			})

			done <- true
			return
		}
	}
}

```

## xrpl/metrics.go

```go
package xrpl

import (
	"sync"
	"time"
)

var (
	txTimes = make(map[string]time.Time)
	mutex   sync.Mutex
)

func SetSubmitted(hash string) {
	mutex.Lock()
	defer mutex.Unlock()
	txTimes[hash] = time.Now()
}

func GetLatency(hash string) float64 {
	mutex.Lock()
	defer mutex.Unlock()

	start, ok := txTimes[hash]
	if !ok {
		return 0
	}

	return float64(time.Since(start).Milliseconds())
}

```

## xrpl/polling.go

```go
package xrpl

import (
	"encoding/json"
	"net/http"
	"time"

	"ripple-poc/ui"
)

func WaitForTx(hash string) {

	for i := 0; i < 20; i++ {

		resp, err := http.Get("https://s.altnet.rippletest.net:51234/tx/" + hash)
		if err != nil {
			time.Sleep(2 * time.Second)
			continue
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)

		if result["validated"] == true {

			latency := GetLatency(hash)

			ui.Broadcast(ui.TxMetric{
				Hash:    hash,
				Status:  "validated (polling)",
				Latency: latency,
			})

			return
		}

		time.Sleep(2 * time.Second)
	}
}

```

## xrpl/rpc.go

```go
package xrpl

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

const rpcURL = "https://s.altnet.rippletest.net:51234"

// 🔁 chamada genérica RPC
func rpcCall(method string, params map[string]interface{}) (map[string]interface{}, error) {

	payload := map[string]interface{}{
		"method": method,
		"params": []map[string]interface{}{params},
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	resp, err := http.Post(rpcURL, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	if result["result"] == nil {
		return nil, fmt.Errorf("invalid rpc response: %v", result)
	}

	return result["result"].(map[string]interface{}), nil
}

/////////////////////////////////////////////////////
// 📊 ACCOUNT
/////////////////////////////////////////////////////

func getAccountInfo(account string) (map[string]interface{}, error) {

	res, err := rpcCall("account_info", map[string]interface{}{
		"account": account,
	})
	if err != nil {
		return nil, err
	}

	data, ok := res["account_data"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("invalid account_data response")
	}

	return data, nil
}

/////////////////////////////////////////////////////
// 📚 LEDGER
/////////////////////////////////////////////////////

func getCurrentLedger() (int, error) {

	res, err := rpcCall("ledger", map[string]interface{}{
		"ledger_index": "validated",
	})
	if err != nil {
		return 0, err
	}

	ledgerIndex, ok := res["ledger_index"].(float64)
	if !ok {
		return 0, fmt.Errorf("invalid ledger_index")
	}

	return int(ledgerIndex), nil
}

/////////////////////////////////////////////////////
// 💰 FEE
/////////////////////////////////////////////////////

func GetNetworkFee() (string, error) {

	res, err := rpcCall("fee", map[string]interface{}{})
	if err != nil {
		return "", err
	}

	drops, ok := res["drops"].(map[string]interface{})
	if !ok {
		return "", fmt.Errorf("invalid fee response")
	}

	baseFee, ok := drops["base_fee"].(string)
	if !ok {
		return "", fmt.Errorf("invalid base_fee")
	}

	return baseFee, nil
}

/////////////////////////////////////////////////////
// 💳 BALANCE
/////////////////////////////////////////////////////

func GetAccountBalance(account string) (string, error) {

	data, err := getAccountInfo(account)
	if err != nil {
		return "", err
	}

	balance, ok := data["Balance"].(string)
	if !ok {
		return "", fmt.Errorf("invalid balance")
	}

	return balance, nil
}

```

## xrpl/sign.go

```go
package xrpl

import (
	"github.com/Peersyst/xrpl-go/xrpl/wallet"
)

// 🔐 SignTransaction - assinatura OFFLINE real
func SignTransaction(
	secret string,
	destination string,
	fee string,
	amount string,
) (string, string, error) {

	// 🔐 wallet
	w, err := wallet.FromSecret(secret)
	if err != nil {
		return "", "", err
	}

	account := w.ClassicAddress.String()

	// 📡 sequence
	accountInfo, err := getAccountInfo(account)
	if err != nil {
		return "", "", err
	}

	sequence := int(accountInfo["Sequence"].(float64))

	// 📡 ledger atual
	ledgerIndex, err := getCurrentLedger()
	if err != nil {
		return "", "", err
	}

	// 🧠 janela segura
	lastLedger := ledgerIndex + 1000

	// 🧾 TX
	tx := map[string]interface{}{
		"TransactionType":    "Payment",
		"Account":            account,
		"Destination":        destination,
		"Amount":             amount,
		"Fee":                fee,
		"Sequence":           sequence,
		"LastLedgerSequence": lastLedger,
	}

	// 🔐 assinatura OFFLINE (AQUI é o segredo)
	txBlob, txHash, err := w.Sign(tx)
	if err != nil {
		return "", "", err
	}

	return txBlob, txHash, nil
}

```

## xrpl/transaction.go

```go
package xrpl

import (
	"bytes"
	"encoding/json"
	"net/http"

	"ripple-poc/ui"
)

func SubmitTransaction(txBlob string) (map[string]interface{}, error) {

	payload := map[string]interface{}{
		"method": "submit",
		"params": []map[string]interface{}{
			{
				"tx_blob": txBlob,
			},
		},
	}

	body, _ := json.Marshal(payload)

	resp, err := http.Post("https://s.altnet.rippletest.net:51234/", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)

	res := result["result"].(map[string]interface{})

	// 📡 evento realtime
	ui.Broadcast(ui.TxMetric{
		Hash:   res["tx_json"].(map[string]interface{})["hash"].(string),
		Status: "submitted",
		Fee:    res["tx_json"].(map[string]interface{})["Fee"].(string),
	})

	return res, nil
}

```

