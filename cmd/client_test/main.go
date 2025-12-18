package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"ue-metrics-collector-5g/internal/domain"

	"github.com/gorilla/websocket"
)

const (
	ServerURL = "http://localhost:8080"
	WSURL     = "ws://localhost:8080/ws"
)

// main runs the test client that fetches historical metrics and connects to the WebSocket stream.
// It prints metrics in a tabular formats.
func main() {
	interrupt := make(chan os.Signal, 1)
	signal.Notify(interrupt, os.Interrupt, syscall.SIGTERM)

	fmt.Println("--- Fetching History ---")
	history := fetchHistory()
	printHeader()

	for _, m := range history {
		printRow(m)
	}

	if len(history) > 0 {
		fmt.Println("--- End of History / Starting Live Stream ---")
	}

	conn, _, err := websocket.DefaultDialer.Dial(WSURL, nil)
	if err != nil {
		log.Fatalf("WebSocket connection failed: %v", err)
	}
	defer conn.Close()

	go func() {
		for {
			var metric domain.ProcessedMetric
			err := conn.ReadJSON(&metric)
			if err != nil {
				log.Printf("Read error: %v", err)
				return
			}
			printRow(metric)
		}
	}()

	<-interrupt
	fmt.Println("\nClient stopped.")
}

// fetchHistory retrieves historical metrics from the server's API endpoint.
func fetchHistory() []domain.ProcessedMetric {
	client := http.Client{Timeout: 2 * time.Second}
	resp, err := client.Get(ServerURL + "/api/history")
	if err != nil {
		return []domain.ProcessedMetric{}
	}
	defer resp.Body.Close()

	var data []domain.ProcessedMetric
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return []domain.ProcessedMetric{}
	}
	return data
}

// printHeader prints the table header for metrics display.
func printHeader() {
	fmt.Printf(
		"%-10s | %-6s | %-6s | %-6s | %-12s | %-12s | %-12s | %-12s\n",
		"TIME", "FRAME", "RSRP", "SNR",
		"DL SPEED", "DL TOTAL",
		"UL SPEED", "UL TOTAL",
	)
	fmt.Println("------------------------------------------------------------------------------------------------")
}

// printRow prints a single row of metrics with fixed column widths.
func printRow(m domain.ProcessedMetric) {
	ts := time.UnixMilli(m.Timestamp).Format("15:04:05")

	fmt.Printf(
		"%-10s | %-6d | %-6.0f | %-6.0f | %-4d blk/s   | %-12d | %-4d blk/s   | %-12d\n",
		ts,
		m.Frame,
		m.RSRP,
		m.SNR,
		m.DlOkDelta,
		m.DlOkTotal,
		m.UlOkDelta,
		m.UlOkTotal,
	)
}
