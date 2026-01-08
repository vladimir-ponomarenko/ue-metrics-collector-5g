package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"math"
	"math/rand"
	"net"
	"time"
)

const (
	SocketPath    = "/tmp/oai_ue_telemetry.sock"
	MagicConst    = 0xFECA0506
	SlotsPerFrame = 20
	MaxFrameNum   = 1024
)

type UeTelemetryMsg struct {
	Magic       uint32
	TimestampNs uint64
	Rnti        uint16
	Frame       uint32
	Slot        uint32

	SsbRsrpDbm     int16
	RssiDbm        int16
	WidebandCqiAvg int16
	SnrDb          int16

	DlBlerOk  uint32
	DlBlerErr uint32
	UlBlerOk  uint32
	UlBlerErr uint32

	BadDci        uint32
	UlAvgCodeRate float32
	UlAvgBps      float32
	UlAvgRbPerTb  float32
	UlAvgSymPerTb float32
}

func main() {

	addr := &net.UnixAddr{Name: SocketPath, Net: "unixgram"}

	conn, err := net.DialUnix("unixgram", nil, addr)
	if err != nil {
		log.Printf("Waiting for collector socket at %s...", SocketPath)

		for i := 0; i < 10; i++ {
			time.Sleep(1 * time.Second)
			conn, err = net.DialUnix("unixgram", nil, addr)
			if err == nil {
				break
			}
		}
		if err != nil {
			log.Fatal("Could not connect to collector:", err)
		}
	}
	defer conn.Close()

	log.Println("Connected to collector. Starting simulation...")

	var (
		frame       uint32
		slot        uint32
		phase       float64
		dlOk, dlErr uint32
		ulOk, ulErr uint32
		badDci      uint32
	)

	ticker := time.NewTicker(10 * time.Millisecond)

	for range ticker.C {
		slot = (slot + 1) % SlotsPerFrame
		if slot == 0 {
			frame = (frame + 1) % MaxFrameNum
		}
		phase += 0.05

		rsrp := -85.0 + 10.0*math.Sin(phase) + rand.Float64()*2
		snr := 20.0 + 5.0*math.Sin(phase)

		dlOk += uint32(rand.Intn(5))
		if rand.Float64() > 0.98 {
			dlErr++
		}

		ulOk += uint32(rand.Intn(3))
		if rand.Float64() > 0.99 {
			ulErr++
		}

		if rand.Float64() > 0.995 {
			badDci++
		}

		codeRate := 0.1 + 0.8*math.Abs(math.Sin(phase))
		bps := codeRate * 4
		rbPerTb := 10.0 + 50.0*math.Abs(math.Sin(phase*0.5))

		msg := UeTelemetryMsg{
			Magic:       MagicConst,
			TimestampNs: uint64(time.Now().UnixNano()),
			Rnti:        0x1234,
			Frame:       frame,
			Slot:        slot,

			SsbRsrpDbm:     int16(rsrp),
			RssiDbm:        int16(rsrp + 15),
			WidebandCqiAvg: int16(math.Max(0, math.Min(15, snr/2))),
			SnrDb:          int16(snr),

			DlBlerOk:  dlOk,
			DlBlerErr: dlErr,
			UlBlerOk:  ulOk,
			UlBlerErr: ulErr,

			BadDci:        badDci,
			UlAvgCodeRate: float32(codeRate),
			UlAvgBps:      float32(bps),
			UlAvgRbPerTb:  float32(rbPerTb),
			UlAvgSymPerTb: 12.5,
		}

		buf := new(bytes.Buffer)
		binary.Write(buf, binary.LittleEndian, msg)

		_, err := conn.Write(buf.Bytes())
		if err != nil {

			log.Println("Write error:", err)
		}
	}
}
