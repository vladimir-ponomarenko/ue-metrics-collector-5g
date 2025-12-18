package ingest

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"log/slog"
	"net"
	"os"
	"sync"
	"time"

	"ue-metrics-collector-5g/internal/domain"
)

// UDSReader handles reading telemetry data from a Unix Domain Socket.
type UDSReader struct {
	socketPath string
	logger     *slog.Logger
	out        chan domain.RawTelemetry
}

// NewUDSReader creates a new Unix Domain Socket reader.
func NewUDSReader(path string, logger *slog.Logger) *UDSReader {
	return &UDSReader{
		socketPath: path,
		logger:     logger,
		out:        make(chan domain.RawTelemetry, 1000), // Buffer to handle peaks
	}
}

// Out returns the output channel for raw telemetry data.
func (r *UDSReader) Out() <-chan domain.RawTelemetry {
	return r.out
}

// Start initializes and starts the Unix Domain Socket listener in a separate goroutine.
// It handles packet validation, decoding, and forwards valid telemetry to the output channel.
func (r *UDSReader) Start(ctx context.Context, wg *sync.WaitGroup) error {
	if err := os.RemoveAll(r.socketPath); err != nil {
		return fmt.Errorf("failed to remove old socket: %w", err)
	}

	conn, err := net.ListenPacket("unixgram", r.socketPath)
	if err != nil {
		return fmt.Errorf("failed to listen: %w", err)
	}

	if err := os.Chmod(r.socketPath, 0777); err != nil {
		r.logger.Warn("chmod failed", "err", err)
	}

	r.logger.Info("Listening for telemetry", "path", r.socketPath)

	wg.Add(1)
	go func() {
		defer wg.Done()
		defer conn.Close()
		defer close(r.out)

		buf := make([]byte, 4096)

		for {
			select {
			case <-ctx.Done():
				return
			default:
				conn.SetReadDeadline(time.Now().Add(1 * time.Second))
				n, _, err := conn.ReadFrom(buf)

				if err != nil {
					continue
				}

				if n < 4 {
					continue
				}

				var msg domain.RawTelemetry
				reader := bytes.NewReader(buf[:n])
				if err := binary.Read(reader, binary.LittleEndian, &msg); err != nil {
					r.logger.Error("Decode error", "err", err)
					continue
				}

				if msg.Magic != domain.MagicConst {
					continue
				}

				select {
				case r.out <- msg:
				default:

				}
			}
		}
	}()

	return nil
}
