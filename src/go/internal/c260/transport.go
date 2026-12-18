package c260

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"math"
	"net"
	"net/netip"
	"time"

	"github.com/bluenviron/gortsplib/v5/pkg/format/rtph264"
	"github.com/bluenviron/gortsplib/v5/pkg/ntp"
	haprtp "github.com/brutella/hap/rtp"
	"github.com/pion/rtcp"
	"github.com/pion/rtp"
	"github.com/pion/srtp/v3"
)

type track struct {
	conn          *net.UDPConn
	suite         haprtp.CryptoSuite
	send, receive *srtp.Context
	report        rtcp.SenderReport
	next          time.Time
	interval      time.Duration
	buf           [1500]byte
}

func randomSuite() haprtp.CryptoSuite {
	s := haprtp.CryptoSuite{MasterKey: make([]byte, 16), MasterSalt: make([]byte, 14)}
	rand.Read(s.MasterKey)
	rand.Read(s.MasterSalt)
	return s
}

func random32() uint32 {
	var b [4]byte
	rand.Read(b[:])
	return binary.BigEndian.Uint32(b[:])
}

const profile = srtp.ProtectionProfileAes128CmHmacSha1_80

func newTrack(addr netip.Addr, port uint16, offer haprtp.CryptoSuite) (*track, error) {
	if port == 0 || offer.Type != haprtp.CryptoSuite_AES_CM_128_HMAC_SHA1_80 {
		return nil, net.InvalidAddrError("invalid SRTP endpoint")
	}
	rx, err := srtp.CreateContext(offer.MasterKey, offer.MasterSalt, profile, srtp.SRTCPReplayProtection(64))
	if err != nil {
		return nil, err
	}
	suite := randomSuite()
	tx, err := srtp.CreateContext(suite.MasterKey, suite.MasterSalt, profile)
	if err != nil {
		return nil, err
	}
	conn, err := net.DialUDP("udp", nil, net.UDPAddrFromAddrPort(netip.AddrPortFrom(addr, port)))
	if err != nil {
		return nil, err
	}
	return &track{conn: conn, suite: suite, send: tx, receive: rx, report: rtcp.SenderReport{SSRC: random32()}}, nil
}

func setup(o haprtp.SetupEndpoints, owner string) (*session, error) {
	peer, err := netip.ParseAddrPort(owner)
	if err != nil {
		return nil, err
	}
	a := o.ControllerAddr
	ip, err := netip.ParseAddr(a.IPAddr)
	if err != nil || ip.WithZone("").Unmap() != peer.Addr().WithZone("").Unmap() {
		return nil, net.InvalidAddrError("controller address mismatch")
	}
	video, err := newTrack(peer.Addr(), a.VideoRtpPort, o.Video)
	if err != nil {
		return nil, err
	}
	audio, err := newTrack(peer.Addr(), a.AudioRtpPort, o.Audio)
	if err != nil {
		video.conn.Close()
		return nil, err
	}
	local := video.conn.LocalAddr().(*net.UDPAddr)
	answer := haprtp.SetupEndpointsResponse{SessionId: o.SessionId, Video: video.suite, Audio: audio.suite,
		SsrcVideo: int32(video.report.SSRC), SsrcAudio: int32(audio.report.SSRC),
		AccessoryAddr: haprtp.Addr{IPVersion: a.IPVersion, IPAddr: local.IP.String(), VideoRtpPort: uint16(local.Port), AudioRtpPort: uint16(audio.conn.LocalAddr().(*net.UDPAddr).Port)}}
	return &session{owner: owner, id: o.SessionId, answer: base64.StdEncoding.EncodeToString(encode(answer)), video: video, audio: audio, start: make(chan selection, 1)}, nil
}

func reportInterval(bits uint32) time.Duration {
	d := time.Duration(float64(math.Float32frombits(bits)) * float64(time.Second))
	if d < 100*time.Millisecond || d > 10*time.Second {
		return time.Second
	}
	return d
}

func (x *session) play(ctx context.Context, h *hub, cfg selection) error {
	p, a := cfg.Video.RTP, cfg.Audio
	mtu := int(p.MTU)
	if mtu == 0 || mtu > 1378 {
		mtu = 1378
	}
	if x.video.conn.RemoteAddr().(*net.UDPAddr).IP.To4() == nil {
		mtu = min(mtu, 1228)
	}
	enc := rtph264.Encoder{PayloadType: p.Payload, SSRC: &x.video.report.SSRC, PacketizationMode: 1, PayloadMaxSize: mtu - 22}
	if err := enc.Init(); err != nil {
		return err
	}
	x.video.interval = reportInterval(p.Interval)
	x.audio.interval = reportInterval(a.RTP.Interval)
	voice := rtp.Packet{Header: rtp.Header{Version: 2, SSRC: x.audio.report.SSRC, PayloadType: a.RTP.Payload, SequenceNumber: uint16(random32()), Timestamp: random32()}}
	step := uint32(a.Params.MS) * 16
	if a.Params.Rate == haprtp.AudioCodecSampleRate24Khz {
		step = uint32(a.Params.MS) * 24
	}
	v, err := h.subscribe(a.Params.MS)
	if err != nil {
		return err
	}
	defer h.unsubscribe(v)
	go x.video.watch(x.cancel)
	var last uint32
	stamp := random32()
	for {
		select {
		case <-ctx.Done():
			return nil
		case f := <-v.frames:
			if f.audio != nil {
				voice.Timestamp += step
				voice.SequenceNumber++
				voice.Payload = f.audio
				if err := x.audio.write(&voice); err != nil {
					return err
				}
				continue
			}
			// Keep the outgoing clock continuous across camera reconnects.
			delta := f.stamp - last
			if delta > 90000 {
				delta = 90000 / 25
			}
			stamp += delta
			last = f.stamp
			packets, err := enc.Encode(f.video)
			if err != nil {
				return err
			}
			for _, pkt := range packets {
				pkt.Timestamp = stamp
				if err := x.video.write(pkt); err != nil {
					return err
				}
			}
		}
	}
}

func (t *track) write(pkt *rtp.Packet) error {
	n, err := pkt.MarshalTo(t.buf[:])
	if err != nil {
		return err
	}
	data, err := t.send.EncryptRTP(t.buf[:0], t.buf[:n], &pkt.Header)
	if err != nil {
		return err
	}
	if _, err = t.conn.Write(data); err != nil {
		return err
	}
	t.report.PacketCount++
	t.report.OctetCount += uint32(len(pkt.Payload))
	now := time.Now()
	if now.Before(t.next) {
		return nil
	}
	t.next = now.Add(t.interval)
	t.report.RTPTime, t.report.NTPTime = pkt.Timestamp, ntp.Encode(now)
	data, err = t.report.Marshal()
	if err != nil {
		return err
	}
	data, err = t.send.EncryptRTCP(t.buf[:0], data, nil)
	if err != nil {
		return err
	}
	_, err = t.conn.Write(data)
	return err
}

// Recover the slot if a controller disappears without sending End.
func (t *track) watch(cancel context.CancelFunc) {
	defer cancel()
	var buf [2048]byte
	deadline := time.Now().Add(30 * time.Second)
	for {
		t.conn.SetReadDeadline(deadline)
		n, err := t.conn.Read(buf[:])
		if err != nil {
			return
		}
		if _, err = t.receive.DecryptRTCP(nil, buf[:n], nil); err == nil {
			deadline = time.Now().Add(30 * time.Second)
		}
	}
}
