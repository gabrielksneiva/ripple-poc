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
