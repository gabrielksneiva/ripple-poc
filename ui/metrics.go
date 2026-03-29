package ui

import "sync"

type TxMetric struct {
	Hash      string  `json:"hash"`
	Status    string  `json:"status"`
	LatencyMs float64 `json:"latency_ms"` // 👈 muda aqui
	Fee       string  `json:"fee"`
}

var (
	totalTx      int
	totalLatency float64
)

var (
	subscribers = make(map[chan TxMetric]bool)
	mutex       sync.Mutex
)

var seenTx = make(map[string]bool)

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

	key := metric.Hash + "-" + metric.Status

	if seenTx[key] {
		return // 🚫 já enviado
	}

	seenTx[key] = true
	mutex.Lock()
	defer mutex.Unlock()

	if metric.Status == "validated" {
		totalTx++
		totalLatency += metric.LatencyMs
	}

	for ch := range subscribers {
		select {
		case ch <- metric:
		default:
		}
	}
}

func GetTPS() float64 {
	return float64(totalTx) / 10.0 // simples (últimos ~10s ideal melhorar depois)
}

func GetAvgLatency() float64 {
	if totalTx == 0 {
		return 0
	}
	return totalLatency / float64(totalTx)
}
