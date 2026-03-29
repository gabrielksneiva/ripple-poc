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

		enriched := map[string]interface{}{
			"hash":        metric.Hash,
			"status":      metric.Status,
			"latency_ms":  metric.LatencyMs,
			"fee":         metric.Fee,
			"tps":         GetTPS(),
			"avg_latency": GetAvgLatency(),
		}

		err := conn.WriteJSON(enriched)
		if err != nil {
			return
		}
	}
}
