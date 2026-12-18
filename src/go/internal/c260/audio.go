package c260

/*
#cgo pkg-config: opus
#include <opus.h>

static OpusEncoder *newVoiceEncoder(void) {
    int err;
    OpusEncoder *enc = opus_encoder_create(8000, 1, OPUS_APPLICATION_VOIP, &err);
    if (enc) {
        opus_encoder_ctl(enc, OPUS_SET_BITRATE(16000));
        opus_encoder_ctl(enc, OPUS_SET_COMPLEXITY(3));
    }
    return enc;
}
*/
import "C"

import (
	"errors"
	"slices"
)

// Opus accepts narrowband input directly. HomeKit's negotiated rate only
// affects the outgoing RTP clock; the Opus decoder handles resampling.
type voiceEncoder struct {
	enc    *C.OpusEncoder
	pcm    []C.opus_int16
	n      int
	output [512]byte
}

func newVoice(ms byte) (*voiceEncoder, error) {
	if ms != 20 && ms != 40 && ms != 60 {
		return nil, errors.New("unsupported Opus packet duration")
	}
	e := C.newVoiceEncoder()
	if e == nil {
		return nil, errors.New("cannot initialize Opus")
	}
	return &voiceEncoder{enc: e, pcm: make([]C.opus_int16, int(ms)*8)}, nil
}

func (e *voiceEncoder) close() { C.opus_encoder_destroy(e.enc) }

func alaw(b byte) int {
	b ^= 0x55
	x := int(b&15)*16 + 8
	if exp := (b >> 4) & 7; exp > 0 {
		x = (x + 256) << (exp - 1)
	}
	if b&128 == 0 {
		return -x
	}
	return x
}

func (e *voiceEncoder) push(data []byte, volume int, send func([]byte)) {
	for _, b := range data {
		e.pcm[e.n] = C.opus_int16(alaw(b) * volume / 100)
		e.n++
		if e.n < len(e.pcm) {
			continue
		}
		n := C.opus_encode(e.enc, &e.pcm[0], C.int(e.n), (*C.uchar)(&e.output[0]), C.opus_int32(len(e.output)))
		e.n = 0
		if n > 0 {
			send(slices.Clone(e.output[:n]))
		}
	}
}
