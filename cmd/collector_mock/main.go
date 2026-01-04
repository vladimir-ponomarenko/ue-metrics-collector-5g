package main

import (
	"encoding/json"
	"log/slog"
	"math"
	"math/rand"
	"net/http"
	"os"
	"sync"
	"time"

	"ue-metrics-collector-5g/internal/domain"

	"github.com/gorilla/websocket"
)

const (
	Port          = ":8080"
	HistorySize   = 300
	SlotsPerFrame = 20
	MaxFrameNum   = 1024
)

type Simulator struct {
	mu      sync.Mutex
	history []domain.ProcessedMetric

	startTime    time.Time
	currentFrame uint32
	currentSlot  uint32

	dlOkTotal  uint32
	dlErrTotal uint32
	ulOkTotal  uint32
	ulErrTotal uint32

	phase float64
}

func NewSimulator() *Simulator {
	s := &Simulator{
		history:   make([]domain.ProcessedMetric, 0, HistorySize),
		startTime: time.Now(),
	}
	s.prefillHistory()
	return s
}

func (s *Simulator) prefillHistory() {
	for i := HistorySize; i > 0; i-- {
		pastTime := time.Now().Add(time.Duration(-i) * time.Second)
		metric := s.generatePoint(pastTime)
		s.history = append(s.history, metric)
	}
}

func (s *Simulator) NextTick() domain.ProcessedMetric {
	s.mu.Lock()
	defer s.mu.Unlock()

	metric := s.generatePoint(time.Now())
	if len(s.history) >= HistorySize {
		s.history = s.history[1:]
	}
	s.history = append(s.history, metric)

	return metric
}

func (s *Simulator) GetHistory() []domain.ProcessedMetric {
	s.mu.Lock()
	defer s.mu.Unlock()
	res := make([]domain.ProcessedMetric, len(s.history))
	copy(res, s.history)
	return res
}

func (s *Simulator) generatePoint(t time.Time) domain.ProcessedMetric {

	framesPassed := 100
	s.currentFrame = (s.currentFrame + uint32(framesPassed)) % MaxFrameNum
	s.currentSlot = (s.currentSlot + 5) % SlotsPerFrame
	s.phase += 0.1
	rsrpBase := -85.0 + 15.0*math.Sin(s.phase)
	rsrp := rsrpBase + (rand.Float64()*4 - 2)

	snr := (rsrp + 115) * 0.8
	if snr > 35 {
		snr = 35
	}
	snr += (rand.Float64()*2 - 1)

	rssi := rsrp + 12.0 + rand.Float64()*2
	cqi := int(math.Max(0, math.Min(15, snr/2)))
	isBurst := math.Sin(s.phase*3) > 0.5

	var dlDelta, ulDelta uint32
	if isBurst {
		dlDelta = 2000 + uint32(rand.Intn(500))
		ulDelta = 100 + uint32(rand.Intn(50))
	} else {
		dlDelta = 100 + uint32(rand.Intn(50))
		ulDelta = 20 + uint32(rand.Intn(10))
	}

	var dlErr, ulErr uint32 = 0, 0
	if snr < 5.0 {
		dlErr = uint32(float64(dlDelta) * 0.1)
	} else if rand.Float64() > 0.95 {
		dlErr = uint32(rand.Intn(5))
	}

	s.dlOkTotal += dlDelta
	s.dlErrTotal += dlErr
	s.ulOkTotal += ulDelta
	s.ulErrTotal += ulErr

	return domain.ProcessedMetric{
		Timestamp: t.UnixMilli(),
		Rnti:      0x4A1,
		Frame:     s.currentFrame,
		Slot:      s.currentSlot,

		RSRP: math.Round(rsrp*10) / 10,
		SNR:  math.Round(snr*10) / 10,
		RSSI: math.Round(rssi*10) / 10,
		CQI:  float64(cqi),

		DlOkDelta:  dlDelta,
		DlErrDelta: dlErr,
		UlOkDelta:  ulDelta,
		UlErrDelta: ulErr,

		DlOkTotal:  s.dlOkTotal,
		DlErrTotal: s.dlErrTotal,
		UlOkTotal:  s.ulOkTotal,
		UlErrTotal: s.ulErrTotal,
	}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	sim := NewSimulator()

	logger.Info("MOCK SERVER STARTED", "url", "http://localhost"+Port)
	logger.Info("Physics simulation: 5G NR Band n78, SCS 30kHz")

	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	http.HandleFunc("/api/history", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		history := sim.GetHistory()
		json.NewEncoder(w).Encode(history)
		logger.Info("History requested", "points", len(history))
	})

	http.HandleFunc("/ws", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			logger.Error("WS upgrade failed", "error", err)
			return
		}
		defer conn.Close()

		logger.Info("Frontend connected via WebSocket")
		ticker := time.NewTicker(1 * time.Second)
		defer ticker.Stop()

		for range ticker.C {
			metric := sim.NextTick()
			if err := conn.WriteJSON(metric); err != nil {
				logger.Info("Frontend disconnected")
				break
			}
		}
	})

	if err := http.ListenAndServe(Port, nil); err != nil {
		logger.Error("Server failed", "error", err)
	}
}
