package processor

import (
	"context"
	"math"
	"sync"
	"time"

	"ue-metrics-collector-5g/internal/domain"
)

// Aggregator processes and aggregates raw telemetry data into meaningful metrics.
type Aggregator struct {
	window    time.Duration
	storage   Storage
	broadcast chan<- domain.ProcessedMetric
}

// Storage defines the interface for storing processed metrics.
type Storage interface {
	Add(m domain.ProcessedMetric)
}

// NewAggregator creates a new aggregator with the specified window duration and storage interface.
// Returns the aggregator instance and a channel for broadcasting processed metrics.
func NewAggregator(window time.Duration, store Storage) (*Aggregator, <-chan domain.ProcessedMetric) {
	ch := make(chan domain.ProcessedMetric, 10)
	return &Aggregator{
		window:    window,
		storage:   store,
		broadcast: ch,
	}, ch
}

// Run starts the aggregation process, processing input telemetry and periodically producing aggregated metrics.
// It runs in a separate goroutine and handles context cancellation.
func (a *Aggregator) Run(ctx context.Context, input <-chan domain.RawTelemetry, wg *sync.WaitGroup) {
	wg.Add(1)
	go func() {
		defer wg.Done()
		defer close(a.broadcast)

		ticker := time.NewTicker(a.window)
		defer ticker.Stop()

		var batch []domain.RawTelemetry

		var prevDlOk, prevDlErr, prevUlOk, prevUlErr uint32
		initialized := false

		for {
			select {
			case <-ctx.Done():
				return
			case msg, ok := <-input:
				if !ok {
					return
				}

				if !initialized {
					prevDlOk = msg.DlBlerOk
					prevDlErr = msg.DlBlerErr
					prevUlOk = msg.UlBlerOk
					prevUlErr = msg.UlBlerErr
					initialized = true
				}
				batch = append(batch, msg)

			case t := <-ticker.C:
				if len(batch) == 0 {
					continue
				}

				var sumRsrp, sumRssi, sumSnr, sumCqi float64
				var sumCodeRate, sumBps, sumRbTb, sumSymTb float64
				for _, m := range batch {
					sumRsrp += float64(m.SsbRsrpDbm)
					sumRssi += float64(m.RssiDbm)
					sumSnr += float64(m.SnrDb)
					sumCqi += float64(m.WidebandCqiAvg)

					sumCodeRate += float64(m.UlAvgCodeRate)
					sumBps += float64(m.UlAvgBps)
					sumRbTb += float64(m.UlAvgRbPerTb)
					sumSymTb += float64(m.UlAvgSymPerTb)
				}
				count := float64(len(batch))

				last := batch[len(batch)-1]

				dDlOk := diff(last.DlBlerOk, prevDlOk)
				dDlErr := diff(last.DlBlerErr, prevDlErr)
				dUlOk := diff(last.UlBlerOk, prevUlOk)
				dUlErr := diff(last.UlBlerErr, prevUlErr)

				prevDlOk = last.DlBlerOk
				prevDlErr = last.DlBlerErr
				prevUlOk = last.UlBlerOk
				prevUlErr = last.UlBlerErr

				var rsrpBeams [domain.TelMaxBeams]float64
				var sinrBeams [domain.TelMaxBeams]float64
				for i := 0; i < domain.TelMaxBeams; i++ {
					rsrpBeams[i] = float64(last.SsbRsrpBeams[i])
					sinrBeams[i] = float64(last.SsbSinrBeams[i])
				}

				metric := domain.ProcessedMetric{
					Timestamp:  t.UnixMilli(),
					Rnti:       last.Rnti,
					Slot:       last.Slot,
					Frame:      last.Frame,
					PhysCellId: last.PhysCellId,

					RSRP: sumRsrp / count,
					RSSI: sumRssi / count,
					SNR:  sumSnr / count,
					CQI:  sumCqi / count,

					N0Power:    float64(last.N0PowerTotDbm),
					Rank:       float64(last.Rank),
					AntennasRx: uint16(last.NbAntennasRx),
					RxGain:     float64(last.RxTotalGainDb),
					NTaOffset:  last.NTaOffset,

					SsbRsrpBeams: rsrpBeams,
					SsbSinrBeams: sinrBeams,

					DlOkDelta:  dDlOk,
					DlErrDelta: dDlErr,
					DlOkTotal:  last.DlBlerOk,
					DlErrTotal: last.DlBlerErr,

					UlOkDelta:     dUlOk,
					UlErrDelta:    dUlErr,
					UlOkTotal:     last.UlBlerOk,
					UlErrTotal:    last.UlBlerErr,
					BadDci:        last.BadDci,
					UlAvgCodeRate: sumCodeRate / count,
					UlAvgBps:      sumBps / count,
					UlAvgRbPerTb:  sumRbTb / count,
					UlAvgSymPerTb: sumSymTb / count,
				}

				a.storage.Add(metric)

				select {
				case a.broadcast <- metric:
				default:
				}

				batch = batch[:0]
			}
		}
	}()
}

// diff calculates the difference between two uint32 values, accounting for potential overflow.
func diff(cur, prev uint32) uint32 {
	if cur >= prev {
		return cur - prev
	}
	return (math.MaxUint32 - prev) + cur + 1
}
