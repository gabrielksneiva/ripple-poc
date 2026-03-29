package xrpl

import (
	"encoding/json"
	"log"
	"time"

	"ripple-poc/ui"

	"github.com/gorilla/websocket"
)

func ListenTx(hash string, start time.Time) {

	conn, _, err := websocket.DefaultDialer.Dial("wss://s.altnet.rippletest.net:51233", nil)
	if err != nil {
		log.Println("WS error:", err)
		return
	}
	defer conn.Close()

	// 🔥 stream global (mais confiável)
	subscribe := map[string]interface{}{
		"command": "subscribe",
		"streams": []string{"transactions"},
	}

	conn.WriteJSON(subscribe)

	for {
		_, msg, err := conn.ReadMessage()
		if err != nil {
			log.Println("read error:", err)
			return
		}

		var data map[string]interface{}
		json.Unmarshal(msg, &data)

		tx, ok := data["transaction"].(map[string]interface{})
		if !ok {
			continue
		}

		txHash, _ := tx["hash"].(string)
		validated, _ := data["validated"].(bool)

		if txHash == hash && validated {

			latency := time.Since(start).Milliseconds()

			ui.Broadcast(ui.TxMetric{
				Hash:      hash,
				Status:    "validated",
				LatencyMs: float64(latency),
			})

			log.Println("✅ VALIDATED:", hash, "latência:", latency, "ms")
			return
		}
	}
}
