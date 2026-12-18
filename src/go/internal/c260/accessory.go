package c260

import (
	"context"
	"errors"
	"log"
	"net/netip"
	"os"

	"github.com/brutella/hap/accessory"
	"github.com/brutella/hap/rtp"
	"github.com/brutella/hap/service"
	"github.com/brutella/hap/tlv8"
	"gopkg.in/yaml.v3"

	"homekit-devices/internal/hapserver"
)

type Config struct {
	HomeKit hapserver.Config `yaml:"homekit"`
	Camera  Camera           `yaml:"camera"`
}

type Camera struct {
	IP       string `yaml:"ip"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
}

func Load(path string) (Config, error) {
	var cfg Config
	f, err := os.Open(path)
	if err != nil {
		return cfg, err
	}
	defer f.Close()
	d := yaml.NewDecoder(f)
	d.KnownFields(true)
	if d.Decode(&cfg) != nil {
		return Config{}, errors.New("invalid camera YAML")
	}
	h := &cfg.HomeKit
	h.Normalize()
	h.ApplyDefaults(hapserver.Config{Name: "C260", Manufacturer: hapserver.DefaultManufacturer, Model: "tapo-c260", Firmware: hapserver.DefaultFirmware})
	if h.ListenAddress == "" {
		h.ListenAddress = ":32045"
	}
	if _, err := netip.ParseAddr(cfg.Camera.IP); err != nil || cfg.Camera.Username == "" || cfg.Camera.Password == "" {
		return Config{}, errors.New("camera.ip, username and password are required")
	}
	return cfg, nil
}

func Run(parent context.Context, cfg Config) error {
	ctx, cancel := context.WithCancel(parent)
	defer cancel()
	h := cfg.HomeKit
	a := accessory.New(accessory.Info{Name: h.Name, Manufacturer: h.Manufacturer, SerialNumber: h.SerialNumber, Model: h.Model, Firmware: h.Firmware}, accessory.TypeIPCamera)
	mic := service.NewMicrophone()
	_ = mic.Volume.SetValue(100)
	a.AddS(mic.S)
	source := newHub(ctx, cfg.Camera, mic)
	for i := range 2 {
		s := service.NewCameraRTPStreamManagement()
		s.SupportedVideoStreamConfiguration.SetValue(videoConfiguration())
		s.SupportedAudioStreamConfiguration.SetValue(audioConfiguration())
		s.SupportedRTPConfiguration.SetValue(encode(rtp.NewConfiguration(rtp.CryptoSuite_AES_CM_128_HMAC_SHA1_80)))
		bindStream(ctx, s, source)
		s.Id = uint64(100 + i*10)
		for j, c := range s.Cs {
			c.Id = s.Id + uint64(j+1)
		}
		a.AddS(s.S)
	}
	srv, err := hapserver.New(h, []*accessory.A{a})
	if err != nil {
		return err
	}
	srv.ServeMux().HandleFunc("/resource", snapshotHandler(srv.IsAuthorized, cfg.Camera))
	log.Printf("HomeKit %s listening on %s", h.Name, h.ListenAddress)
	return srv.ListenAndServe(ctx)
}

func encode(v any) []byte {
	b, err := tlv8.Marshal(v)
	if err != nil {
		panic(err)
	} // Fixed HAP structures only.
	return b
}

func videoConfiguration() []byte {
	v := rtp.NewH264VideoCodecConfiguration()
	v.Parameters.Profiles = []rtp.VideoCodecProfile{{Id: rtp.VideoCodecProfileHigh}}
	v.Attributes = []rtp.VideoCodecAttributes{{Width: 1280, Height: 720, Framerate: 25}}
	return encode(rtp.VideoStreamConfiguration{Codecs: []rtp.VideoCodecConfiguration{v}})
}

// Two sample-rate tags in one codec (hap's AudioCodecParameters holds only one).
func audioConfiguration() []byte {
	return []byte{1, 19, 1, 1, rtp.AudioCodecType_Opus, 2, 14,
		1, 1, 1, 2, 1, rtp.AudioCodecBitrateVariable,
		3, 1, rtp.AudioCodecSampleRate16Khz, 0, 0, 3, 1, rtp.AudioCodecSampleRate24Khz,
		2, 1, 0}
}
