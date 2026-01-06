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
	TelMaxBeams   = 4
)

type UeTelemetryMsg struct {
	Magic       uint32
	TimestampNs uint64
	Rnti        uint16
	Frame       uint32
	Slot        uint32
	PhysCellId  uint16

	SsbRsrpDbm     int16
	RssiDbm        int16
	WidebandCqiAvg int16
	SnrDb          int16
	N0PowerTotDbm  int16
	Rank           uint8
	NbAntennasRx   uint8
	RxTotalGainDb  uint32
	NTaOffset      int32

	SsbRsrpBeams [TelMaxBeams]int16
	SsbSinrBeams [TelMaxBeams]float32

	DlBlerOk      uint32
	DlBlerErr     uint32
	UlBlerOk      uint32
	UlBlerErr     uint32
	BadDci        uint32
	UlAvgCodeRate float32
	UlAvgBps      float32
	UlAvgRbPerTb  float32
	UlAvgSymPerTb float32
}

func main() {
	addr := &net.UnixAddr{Name: SocketPath, Net: "unixgram"}

	var conn net.Conn
	var err error
	for i := 0; i < 5; i++ {
		conn, err = net.DialUnix("unixgram", nil, addr)
		if err == nil {
			break
		}
		log.Printf("Waiting for collector socket at %s...", SocketPath)
		time.Sleep(1 * time.Second)
	}
	if err != nil {
		log.Fatal("Could not connect to collector:", err)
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
		if snr < 10 {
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

		var rsrpBeams [TelMaxBeams]int16
		var sinrBeams [TelMaxBeams]float32
		rsrpBeams[0] = int16(rsrp)
		sinrBeams[0] = float32(snr)
		for i := 1; i < TelMaxBeams; i++ {
			rsrpBeams[i] = int16(rsrp - float64(5*i) + rand.Float64())
			sinrBeams[i] = float32(snr - float64(3*i) + rand.Float64())
		}

		msg := UeTelemetryMsg{
			Magic:       MagicConst,
			TimestampNs: uint64(time.Now().UnixNano()),
			Rnti:        0x1234,
			Frame:       frame,
			Slot:        slot,
			PhysCellId:  222,

			SsbRsrpDbm:     int16(rsrp),
			RssiDbm:        int16(rsrp + 15),
			WidebandCqiAvg: int16(math.Max(0, math.Min(15, snr/2))),
			SnrDb:          int16(snr),
			N0PowerTotDbm:  -114,
			Rank:           1,
			NbAntennasRx:   1,
			RxTotalGainDb:  115,
			NTaOffset:      800,

			SsbRsrpBeams: rsrpBeams,
			SsbSinrBeams: sinrBeams,

			DlBlerOk:      dlOk,
			DlBlerErr:     dlErr,
			UlBlerOk:      ulOk,
			UlBlerErr:     ulErr,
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
