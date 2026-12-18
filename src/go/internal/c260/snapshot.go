package c260

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/bluenviron/gortsplib/v5"
	"github.com/bluenviron/gortsplib/v5/pkg/description"
	"github.com/bluenviron/gortsplib/v5/pkg/format"
	"github.com/pion/rtp"
)

func (cam Camera) snapshot(parent context.Context) ([]byte, error) {
	ctx, cancel := context.WithTimeout(parent, 5*time.Second)
	defer cancel()
	result := make(chan []byte, 1)
	err := cam.read(ctx, "/stream8", func(c *gortsplib.Client, d *description.Session) error {
		var jpeg *format.MJPEG
		media := d.FindFormat(&jpeg)
		if media == nil {
			return errors.New("JPEG missing")
		}
		dec, err := jpeg.CreateDecoder()
		if err != nil {
			return err
		}
		if _, err = c.Setup(d.BaseURL, media, 0, 0); err != nil {
			return err
		}
		c.OnPacketRTP(media, jpeg, func(pkt *rtp.Packet) {
			if data, err := dec.Decode(pkt); err == nil {
				select {
				case result <- cameraJPEG(data):
					cancel()
				default:
				}
			}
		})
		return nil
	})
	select {
	case data := <-result:
		return data, nil
	default:
		return nil, err
	}
}

// This firmware sends a complete JPEG in the RFC 2435 scan payload. Strip
// the synthetic header added by the depacketizer only for that variant.
func cameraJPEG(data []byte) []byte {
	if i := bytes.Index(data, []byte{0xff, 0xda, 0, 12}); i >= 0 && len(data) >= i+16 {
		scan := data[i+14:]
		if bytes.HasPrefix(scan, []byte{0xff, 0xd8}) {
			return scan
		}
	}
	return data
}

func snapshotHandler(authorized func(*http.Request) bool, cam Camera) http.HandlerFunc {
	var mu sync.Mutex
	var cached []byte
	var captured time.Time
	get := func(ctx context.Context) ([]byte, error) {
		mu.Lock()
		defer mu.Unlock()
		if time.Since(captured) < 5*time.Second {
			return cached, nil
		}
		data, err := cam.snapshot(ctx)
		if err != nil {
			return nil, err
		}
		cached, captured = data, time.Now()
		return data, nil
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if !authorized(r) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		var req struct {
			Type string `json:"resource-type"`
		}
		if r.Method != http.MethodPost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil || req.Type != "image" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		data, err := get(r.Context())
		if err != nil {
			log.Printf("snapshot failed (%T)", err)
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Content-Length", strconv.Itoa(len(data)))
		_, _ = w.Write(data)
	}
}
