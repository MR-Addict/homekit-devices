package c260

import (
	"bytes"
	"context"
	"encoding/base64"
	"image/jpeg"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/brutella/hap"
	haprtp "github.com/brutella/hap/rtp"
	"github.com/brutella/hap/service"
	"github.com/pion/rtp"
	"github.com/pion/srtp/v3"
)

func TestALawAndOpus(t *testing.T) {
	for b, want := range map[byte]int{0xd5: 8, 0x55: -8, 0xaa: 32256, 0x2a: -32256} {
		if got := alaw(b); got != want {
			t.Fatalf("%x: %d", b, got)
		}
	}
	for _, ms := range []byte{20, 40, 60} {
		e, err := newVoice(ms)
		if err != nil {
			t.Fatal(err)
		}
		var packets [][]byte
		send := func(data []byte) { packets = append(packets, data) }
		e.push(make([]byte, 79), 100, send)
		e.push(make([]byte, 16*int(ms)-79), 100, send)
		e.close()
		if len(packets) != 2 || len(packets[0]) == 0 || len(packets[1]) == 0 {
			t.Fatalf("%dms: invalid packets", ms)
		}
	}
}

func TestBackpressureAndKeyframe(t *testing.T) {
	slow := &viewer{frames: make(chan frame, 1), ms: 20}
	fast := &viewer{frames: make(chan frame, 4), ms: 60}
	h := hub{viewers: map[*viewer]bool{slow: true, fast: true}}
	delta := frame{video: [][]byte{{1}}}
	key := frame{video: [][]byte{{5}}, key: true}
	h.publish(delta, 0)
	h.publish(key, 0)
	h.publish(delta, 0)
	if slow.ready || !fast.ready || len(fast.frames) != 2 {
		t.Fatal("viewers did not recover independently")
	}
	<-slow.frames
	h.publish(delta, 0)
	h.publish(frame{audio: []byte{1}}, 20)
	if len(slow.frames) != 0 || len(fast.frames) != 3 {
		t.Fatal("sent delta or wrong packet duration")
	}
	h.publish(key, 0)
	if !slow.ready {
		t.Fatal("failed to recover at keyframe")
	}
}

func TestReservation(t *testing.T) {
	s := service.NewCameraRTPStreamManagement()
	bindStream(t.Context(), s, nil)
	r := httptest.NewRequest(http.MethodPut, "/characteristics", nil)
	r.RemoteAddr = "127.0.0.1:5050"
	o := haprtp.SetupEndpoints{SessionId: make([]byte, 16), Video: randomSuite(), Audio: randomSuite(), ControllerAddr: haprtp.Addr{IPAddr: "127.0.0.1", VideoRtpPort: 12345, AudioRtpPort: 12346}}
	value := base64.StdEncoding.EncodeToString(encode(o))
	answer, status := s.SetupEndpoints.SetValueRequest(value, r)
	if status != 0 {
		t.Fatal(status)
	}
	if _, status = s.SetupEndpoints.SetValueRequest(value, r); status != hap.JsonStatusResourceBusy {
		t.Fatal("reserved slot reused")
	}
	if got, _ := s.SetupEndpoints.ValueRequest(nil); got == answer || len(s.SetupEndpoints.Value()) != 0 {
		t.Fatal("exposed SRTP keys")
	}
	end := base64.StdEncoding.EncodeToString(encode(struct {
		Command haprtp.SessionControlCommand `tlv8:"1"`
	}{haprtp.SessionControlCommand{Identifier: o.SessionId}}))
	r.RemoteAddr = "127.0.0.1:5051"
	if _, status = s.SelectedRTPStreamConfiguration.SetValueRequest(end, r); status == 0 {
		t.Fatal("another client ended the session")
	}
	r.RemoteAddr = "127.0.0.1:5050"
	if _, status = s.SelectedRTPStreamConfiguration.SetValueRequest(end, r); status != 0 {
		t.Fatal(status)
	}
	if !bytes.Equal(s.StreamingStatus.Value(), []byte{1, 1, 0}) {
		t.Fatal("slot not released")
	}
	o.ControllerAddr.IPAddr = "192.0.2.1"
	if _, err := setup(o, r.RemoteAddr); err == nil {
		t.Fatal("accepted a third-party destination")
	}
}

func TestSnapshotAuthorization(t *testing.T) {
	w := httptest.NewRecorder()
	snapshotHandler(func(*http.Request) bool { return false }, Camera{})(w, httptest.NewRequest("POST", "/resource", nil))
	if w.Code != 401 {
		t.Fatal(w.Code)
	}
}

func TestCameraJPEG(t *testing.T) {
	header := []byte{0xff, 0xd8, 0xff, 0xda, 0, 12, 3, 0, 0, 1, 17, 2, 17, 0, 63, 0}
	image := append(bytes.Clone(header), 1, 2, 3, 0xff, 0xd9)
	for _, data := range [][]byte{image, append(bytes.Clone(header), image...)} {
		if !bytes.Equal(cameraJPEG(data), image) {
			t.Fatal("incorrect JPEG header")
		}
	}
}

// Opt-in only. No snapshots, audio, or credentials are written to disk.
func TestLive(t *testing.T) {
	path := os.Getenv("C260_TEST_CONFIG")
	if path == "" {
		t.Skip("set C260_TEST_CONFIG for live test")
	}
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 12*time.Second)
	defer cancel()
	mic := service.NewMicrophone()
	_ = mic.Volume.SetValue(100)
	h := newHub(ctx, cfg.Camera, mic)
	var sel selection
	sel.Video.RTP = params{Payload: 99, MTU: 1300}
	sel.Audio.RTP.Payload = 110
	sel.Audio.Params.MS = 20
	sel.Audio.Params.Rate = haprtp.AudioCodecSampleRate16Khz
	for range 2 {
		var ports []uint16
		var endpoints []*net.UDPConn
		for range 2 {
			conn, err := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Close()
			ports = append(ports, uint16(conn.LocalAddr().(*net.UDPAddr).Port))
			endpoints = append(endpoints, conn)
		}
		o := haprtp.SetupEndpoints{SessionId: make([]byte, 16), Video: randomSuite(), Audio: randomSuite(), ControllerAddr: haprtp.Addr{IPAddr: "127.0.0.1", VideoRtpPort: ports[0], AudioRtpPort: ports[1]}}
		x, err := setup(o, "127.0.0.1:5050")
		if err != nil {
			t.Fatal(err)
		}
		x.cancel = cancel
		defer x.video.conn.Close()
		defer x.audio.conn.Close()
		go x.play(ctx, h, sel)
		for i, track := range []*track{x.video, x.audio} {
			rx, err := srtp.CreateContext(track.suite.MasterKey, track.suite.MasterSalt, profile)
			if err != nil {
				t.Fatal(err)
			}
			var buf [1500]byte
			deadline, _ := ctx.Deadline()
			endpoints[i].SetReadDeadline(deadline)
			n, _, err := endpoints[i].ReadFromUDP(buf[:])
			if err != nil {
				t.Fatal(err)
			}
			var header rtp.Header
			if _, err = rx.DecryptRTP(nil, buf[:n], &header); err != nil || header.PayloadType != []byte{99, 110}[i] {
				t.Fatalf("invalid RTP: %v", err)
			}
		}
	}
	data, err := cfg.Camera.snapshot(ctx)
	if err != nil {
		t.Fatalf("snapshot failed (%T)", err)
	}
	img, err := jpeg.Decode(bytes.NewReader(data))
	if err != nil || img.Bounds().Dx() != 640 || img.Bounds().Dy() != 360 {
		t.Fatalf("invalid snapshot: %v", err)
	}
}
