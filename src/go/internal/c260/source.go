package c260

import (
	"context"
	"errors"
	"log"
	"net"
	"net/url"
	"sync"
	"time"

	"github.com/bluenviron/gortsplib/v5"
	"github.com/bluenviron/gortsplib/v5/pkg/base"
	"github.com/bluenviron/gortsplib/v5/pkg/description"
	"github.com/bluenviron/gortsplib/v5/pkg/format"
	"github.com/bluenviron/mediacommon/v2/pkg/codecs/h264"
	"github.com/brutella/hap/service"
	"github.com/pion/rtp"
)

func (cam Camera) read(ctx context.Context, path string, setup func(*gortsplib.Client, *description.Session) error) error {
	u := &base.URL{Scheme: "rtsp", Host: net.JoinHostPort(cam.IP, "554"), Path: path, User: url.UserPassword(cam.Username, cam.Password)}
	c := &gortsplib.Client{Scheme: u.Scheme, Host: u.Host, Protocol: new(gortsplib.ProtocolTCP), ReadTimeout: 5 * time.Second, WriteTimeout: 3 * time.Second}
	if err := c.Start(); err != nil {
		return err
	}
	defer c.Close()
	stop := context.AfterFunc(ctx, c.Close)
	defer stop()
	d, _, err := c.Describe(u)
	if err != nil {
		return err
	}
	if err = setup(c, d); err != nil {
		return err
	}
	if _, err = c.Play(nil); err != nil {
		return err
	}
	return c.Wait()
}

type frame struct {
	video [][]byte
	key   bool
	stamp uint32
	audio []byte
}

type viewer struct {
	frames chan frame
	ready  bool
	ms     byte
}

// One RTSP connection for both viewers. Only encoded frames cross queues.
type hub struct {
	parent     context.Context
	camera     Camera
	mic        *service.Microphone
	mu         sync.Mutex
	viewers    map[*viewer]bool
	voices     map[byte]*voiceEncoder
	stop       context.CancelFunc
	generation uint64
}

func newHub(ctx context.Context, cam Camera, mic *service.Microphone) *hub {
	return &hub{parent: ctx, camera: cam, mic: mic, viewers: make(map[*viewer]bool), voices: make(map[byte]*voiceEncoder)}
}

func (h *hub) subscribe(ms byte) (*viewer, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if ms != 0 && h.voices[ms] == nil {
		voice, err := newVoice(ms)
		if err != nil {
			return nil, err
		}
		h.voices[ms] = voice
	}
	v := &viewer{ms: ms, frames: make(chan frame, 12)}
	h.viewers[v] = true
	if len(h.viewers) == 1 {
		ctx, cancel := context.WithCancel(h.parent)
		h.stop = cancel
		h.generation++
		go h.run(ctx, h.generation)
	}
	return v, nil
}

func (h *hub) unsubscribe(v *viewer) {
	h.mu.Lock()
	defer h.mu.Unlock()
	delete(h.viewers, v)
	if len(h.viewers) == 0 {
		h.stop()
		h.generation++
	}
	for other := range h.viewers {
		if other.ms == v.ms {
			return
		}
	}
	if e := h.voices[v.ms]; e != nil {
		e.close()
		delete(h.voices, v.ms)
	}
}

func (h *hub) run(ctx context.Context, gen uint64) {
	for ctx.Err() == nil {
		err := h.camera.read(ctx, "/stream2", func(c *gortsplib.Client, d *description.Session) error {
			var video *format.H264
			vm := d.FindFormat(&video)
			if vm == nil {
				return errors.New("H.264 missing")
			}
			dec, err := video.CreateDecoder()
			if err != nil {
				return err
			}
			if _, err = c.Setup(d.BaseURL, vm, 0, 0); err != nil {
				return err
			}
			c.OnPacketRTP(vm, video, func(pkt *rtp.Packet) {
				au, err := dec.Decode(pkt)
				if err != nil {
					return
				}
				key := h264.IsRandomAccess(au)
				if key {
					if sps, pps := video.SafeParams(); sps != nil && pps != nil {
						au = append([][]byte{sps, pps}, au...)
					}
				}
				h.mu.Lock()
				defer h.mu.Unlock()
				if h.generation == gen {
					h.publish(frame{video: au, key: key, stamp: pkt.Timestamp}, 0)
				}
			})
			var audio *format.G711
			am := d.FindFormat(&audio)
			if am == nil || audio.MULaw || audio.SampleRate != 8000 || audio.ChannelCount != 1 {
				log.Print("PCMA/8000 missing, video only")
				return nil
			}
			if _, err = c.Setup(d.BaseURL, am, 0, 0); err != nil {
				return err
			}
			c.OnPacketRTP(am, audio, func(pkt *rtp.Packet) {
				h.mu.Lock()
				defer h.mu.Unlock()
				if h.generation != gen {
					return
				}
				volume := h.mic.Volume.Value()
				if h.mic.Mute.Value() {
					volume = 0
				}
				for ms, e := range h.voices {
					e.push(pkt.Payload, volume, func(data []byte) { h.publish(frame{audio: data}, ms) })
				}
			})
			return nil
		})
		if ctx.Err() != nil {
			return
		}
		log.Printf("RTSP disconnected (%T), reconnecting", err)
		h.mu.Lock()
		if h.generation == gen {
			for v := range h.viewers {
				v.ready = false
			}
		}
		h.mu.Unlock()
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Second):
		}
	}
}

// Never let a slow viewer block the camera or another viewer. After dropping
// a video frame, wait for an independent frame to resume that viewer.
func (h *hub) publish(f frame, ms byte) {
	for v := range h.viewers {
		if ms != 0 && v.ms != ms {
			continue
		}
		if !v.ready && !f.key {
			continue
		}
		select {
		case v.frames <- f:
			v.ready = true
		default:
			if f.video != nil {
				v.ready = false
			}
		}
	}
}
