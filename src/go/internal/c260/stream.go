package c260

import (
	"bytes"
	"context"
	"encoding/base64"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/brutella/hap"
	"github.com/brutella/hap/characteristic"
	"github.com/brutella/hap/rtp"
	"github.com/brutella/hap/service"
	"github.com/brutella/hap/tlv8"
)

// A HomeKit stream management service holds one reservation or active viewer.
type stream struct {
	mu      sync.Mutex
	source  *hub
	active  *characteristic.Active
	status  *characteristic.StreamingStatus
	current *session
}

type session struct {
	owner        string
	id           []byte
	answer       string
	selected     string
	video, audio *track
	cancel       context.CancelFunc
	start        chan selection
}

// HAP uses tag 5 for video MTU and for the audio comfort-noise payload type.
type params struct {
	Payload  byte   `tlv8:"1"`
	Interval uint32 `tlv8:"4,optional"` // IEEE 754 seconds
	MTU      uint16 `tlv8:"5,optional"`
}

type selection struct {
	Command rtp.SessionControlCommand `tlv8:"1"`
	Video   struct {
		RTP params `tlv8:"4"`
	} `tlv8:"2"`
	Audio struct {
		Codec  byte `tlv8:"1"`
		Params struct {
			Rate byte `tlv8:"3"`
			MS   byte `tlv8:"4,optional"`
		} `tlv8:"2"`
		RTP params `tlv8:"3"`
	} `tlv8:"3"`
}

func decode(v any, dst any) bool {
	str, ok := v.(string)
	if !ok || len(str) > 4096 {
		return false
	}
	b, err := base64.StdEncoding.DecodeString(str)
	return err == nil && tlv8.Unmarshal(b, dst) == nil
}

func bindStream(ctx context.Context, svc *service.CameraRTPStreamManagement, h *hub) {
	s := &stream{source: h, active: characteristic.NewActive(), status: svc.StreamingStatus}
	s.active.SetMinValue(0)
	s.active.SetMaxValue(1)
	s.active.SetStepValue(1)
	s.active.ValidVals = []int{0, 1}
	_ = s.active.SetValue(1)
	svc.AddC(s.active.C)
	s.setStatus(rtp.StreamingStatusAvailable)
	s.active.OnValueRemoteUpdate(func(int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		s.stop()
	})
	// Do not cache SRTP material in characteristic values or /accessories.
	svc.SetupEndpoints.RemoteWriteFunc = func(v any, r *http.Request) (any, int) {
		var offer rtp.SetupEndpoints
		if !decode(v, &offer) || len(offer.SessionId) != 16 {
			return nil, hap.JsonStatusInvalidValueInRequest
		}
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.current != nil || s.active.Value() == 0 {
			return nil, hap.JsonStatusResourceBusy
		}
		x, err := setup(offer, r.RemoteAddr)
		if err != nil {
			return nil, hap.JsonStatusInvalidValueInRequest
		}
		child, cancel := context.WithCancel(ctx)
		x.cancel = cancel
		s.current = x
		s.setStatus(rtp.StreamingStatusBusy)
		go s.run(child, x)
		return x.answer, 0
	}
	svc.SetupEndpoints.ValueRequestFunc = func(r *http.Request) (any, int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if r != nil && s.current != nil && s.current.owner == r.RemoteAddr {
			return s.current.answer, 0
		}
		return base64.StdEncoding.EncodeToString([]byte{2, 1, rtp.SessionStatusError}), 0
	}
	svc.SelectedRTPStreamConfiguration.ValueRequestFunc = func(r *http.Request) (any, int) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if r != nil && s.current != nil && s.current.owner == r.RemoteAddr && s.current.selected != "" {
			return s.current.selected, 0
		}
		return base64.StdEncoding.EncodeToString([]byte{1, 3, 2, 1, rtp.SessionControlCommandTypeSuspend}), 0
	}
	svc.SelectedRTPStreamConfiguration.RemoteWriteFunc = s.selectStream
}

func (s *stream) setStatus(status byte) {
	s.status.SetValue(encode(rtp.StreamingStatus{Status: status}))
}

func (s *stream) stop() {
	if x := s.current; x != nil {
		x.cancel()
		x.video.conn.Close()
		x.audio.conn.Close()
		s.current = nil
	}
	if s.active.Value() == 0 {
		s.setStatus(rtp.StreamingStatusUnavailable)
	} else {
		s.setStatus(rtp.StreamingStatusAvailable)
	}
}

func (s *stream) run(ctx context.Context, x *session) {
	select {
	case cfg := <-x.start:
		if err := x.play(ctx, s.source, cfg); err != nil && ctx.Err() == nil {
			log.Printf("stream stopped: %v", err)
		}
	case <-time.After(15 * time.Second):
	case <-ctx.Done():
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.current == x {
		s.stop()
	}
}

func (s *stream) selectStream(v any, r *http.Request) (any, int) {
	var cfg selection
	if !decode(v, &cfg) || len(cfg.Command.Identifier) != 16 {
		return nil, hap.JsonStatusInvalidValueInRequest
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	x := s.current
	if x == nil && cfg.Command.Type == rtp.SessionControlCommandTypeEnd {
		return nil, 0
	}
	if x == nil || x.owner != r.RemoteAddr || !bytes.Equal(cfg.Command.Identifier, x.id) {
		return nil, hap.JsonStatusInvalidValueInRequest
	}
	switch cfg.Command.Type {
	case rtp.SessionControlCommandTypeStart:
		p, a := cfg.Video.RTP, &cfg.Audio
		if x.selected != "" || p.Payload < 96 || p.Payload > 127 || (p.MTU != 0 && p.MTU < 256) {
			return nil, hap.JsonStatusInvalidValueInRequest
		}
		if a.RTP.Payload != 0 {
			if a.Params.MS == 0 {
				a.Params.MS = 20
			}
			if a.Codec != rtp.AudioCodecType_Opus || a.RTP.Payload < 96 || a.RTP.Payload > 127 ||
				(a.Params.Rate != rtp.AudioCodecSampleRate16Khz && a.Params.Rate != rtp.AudioCodecSampleRate24Khz) ||
				(a.Params.MS != 20 && a.Params.MS != 40 && a.Params.MS != 60) {
				return nil, hap.JsonStatusInvalidValueInRequest
			}
		} else {
			a.Params.MS = 0
		}
		x.selected = v.(string)
		x.start <- cfg
	case rtp.SessionControlCommandTypeEnd:
		s.stop()
	case rtp.SessionControlCommandTypeReconfigure:
		// The encoder in stream2 runs at a fixed resolution and bitrate.
	default:
		return nil, hap.JsonStatusInvalidValueInRequest
	}
	return nil, 0
}
