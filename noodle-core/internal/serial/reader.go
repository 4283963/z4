package serial

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/tarm/serial"
)

type Reading struct {
	SensorID     uint32
	TemperatureC float32
	HumidityPct  float32
	TimestampMs  uint64
	GridX        int32
	GridY        int32
	GridZ        int32
}

type Reader struct {
	device string
	baud   int
	mu     sync.Mutex
	port   *serial.Port
}

func NewReader(device string, baud int) *Reader {
	return &Reader{device: device, baud: baud}
}

func (r *Reader) Open() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cfg := &serial.Config{
		Name:        r.device,
		Baud:        r.baud,
		ReadTimeout: time.Second,
		Size:        8,
	}
	p, err := serial.OpenPort(cfg)
	if err != nil {
		return fmt.Errorf("open %s: %w", r.device, err)
	}
	r.port = p
	return nil
}

func (r *Reader) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.port != nil {
		err := r.port.Close()
		r.port = nil
		return err
	}
	return nil
}

const frameSize = 38

func (r *Reader) ReadLoop(ctx context.Context, onReading func(Reading)) error {
	if r.port == nil {
		if err := r.Open(); err != nil {
			return err
		}
	}

	buf := make([]byte, 4096)
	var frameBuf []byte

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}

		n, err := r.port.Read(buf)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			continue
		}
		if n == 0 {
			continue
		}

		frameBuf = append(frameBuf, buf[:n]...)

		for len(frameBuf) >= frameSize {
			magic := string(frameBuf[:4])
			if magic != "NDLE" {
				frameBuf = frameBuf[1:]
				continue
			}

			raw := make([]byte, frameSize)
			copy(raw, frameBuf[:frameSize])
			frameBuf = frameBuf[frameSize:]

			sum := uint32(0)
			for i := 0; i < frameSize-2; i++ {
				sum += uint32(raw[i])
			}
			expected := uint16(sum & 0xFFFF)
			got := binary.LittleEndian.Uint16(raw[frameSize-2:])
			if expected != got {
				continue
			}

			rd := Reading{
				SensorID:     binary.LittleEndian.Uint32(raw[4:8]),
				TemperatureC: math.Float32frombits(binary.LittleEndian.Uint32(raw[8:12])),
				HumidityPct:  math.Float32frombits(binary.LittleEndian.Uint32(raw[12:16])),
				TimestampMs:  binary.LittleEndian.Uint64(raw[16:24]),
				GridX:        int32(binary.LittleEndian.Uint32(raw[24:28])),
				GridY:        int32(binary.LittleEndian.Uint32(raw[28:32])),
				GridZ:        int32(binary.LittleEndian.Uint32(raw[32:36])),
			}
			onReading(rd)
		}
	}
}
