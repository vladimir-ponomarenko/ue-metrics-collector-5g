package domain

// TODO: Checking the validity of values:

// MagicConst is the magic number used to validate telemetry packets.
const MagicConst = 0xFECA0506

// TelMaxBeams matches the C header constant for beam arrays.
const TelMaxBeams = 4

// RawTelemetry represents the raw telemetry data received from the UE.
type RawTelemetry struct {
	Magic          uint32 // Magic number to validate packet integrity
	TimestampNs    uint64 // Timestamp in nanoseconds
	Rnti           uint16 // Radio Network Temporary Identifier
	Frame          uint32 // Frame number
	Slot           uint32 // Slot number
	PhysCellId     uint16
	SsbRsrpDbm     int16 // SSB Reference Signal Received Power in dBm
	RssiDbm        int16 // Received Signal Strength Indicator in dBm
	WidebandCqiAvg int16 // Wideband Channel Quality Indicator average
	SnrDb          int16 // Signal-to-Noise Ratio in dB
	N0PowerTotDbm  int16
	Rank           uint8
	NbAntennasRx   uint8
	RxTotalGainDb  uint32
	NTaOffset      int32

	SsbRsrpBeams [TelMaxBeams]int16
	SsbSinrBeams [TelMaxBeams]float32

	DlBlerOk      uint32 // Downlink Block Error Rate OK counter
	DlBlerErr     uint32 // Downlink Block Error Rate Error counter
	UlBlerOk      uint32 // Uplink Block Error Rate OK counter
	UlBlerErr     uint32 // Uplink Block Error Rate Error counter
	BadDci        uint32
	UlAvgCodeRate float32
	UlAvgBps      float32
	UlAvgRbPerTb  float32
	UlAvgSymPerTb float32
}

// ProcessedMetric represents the processed metrics ready for frontend/CLI consumption.
type ProcessedMetric struct {
	Timestamp  int64  `json:"ts"`    // Unix timestamp in milliseconds
	Rnti       uint16 `json:"rnti"`  // Radio Network Temporary Identifier
	Slot       uint32 `json:"slot"`  // Slot number
	Frame      uint32 `json:"frame"` // Frame number
	PhysCellId uint16 `json:"pci"`

	RSRP       float64 `json:"rsrp"` // Reference Signal Received Power in dBm
	SNR        float64 `json:"snr"`  // Signal-to-Noise Ratio in dB
	RSSI       float64 `json:"rssi"` // Received Signal Strength Indicator in dBm
	CQI        float64 `json:"cqi"`  // Channel Quality Indicator
	N0Power    float64 `json:"n0_power"`
	Rank       float64 `json:"rank"`
	AntennasRx uint16  `json:"antennas_rx"`
	RxGain     float64 `json:"rx_gain"`
	NTaOffset  int32   `json:"nta_offset"`

	SsbRsrpBeams [TelMaxBeams]float64 `json:"ssb_rsrp_beams"`
	SsbSinrBeams [TelMaxBeams]float64 `json:"ssb_sinr_beams"`

	DlOkDelta     uint32  `json:"dl_ok_delta"`  // Successful DL transmissions in last second
	DlErrDelta    uint32  `json:"dl_err_delta"` // Failed DL transmissions in last second
	DlOkTotal     uint32  `json:"dl_ok_total"`  // Cumulative successful DL transmissions
	DlErrTotal    uint32  `json:"dl_err_total"` // Cumulative failed DL transmissions
	UlOkDelta     uint32  `json:"ul_ok_delta"`  // Successful UL transmissions in last second
	UlErrDelta    uint32  `json:"ul_err_delta"` // Failed UL transmissions in last second
	UlOkTotal     uint32  `json:"ul_ok_total"`  // Cumulative successful UL transmissions
	UlErrTotal    uint32  `json:"ul_err_total"` // Cumulative failed UL transmissions
	BadDci        uint32  `json:"bad_dci"`
	UlAvgCodeRate float64 `json:"ul_code_rate"`
	UlAvgBps      float64 `json:"ul_bps"`
	UlAvgRbPerTb  float64 `json:"ul_rb_tb"`
	UlAvgSymPerTb float64 `json:"ul_sym_tb"`
}
