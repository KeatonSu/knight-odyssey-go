package audio

import (
	"bytes"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

// Manager plays synthesized looping BGM and polyphonic SFX with live volume control.
type Manager struct {
	ctx        *audio.Context
	bgmData    map[string][]byte
	sfxData    map[string][]byte
	bgmPlayer  *audio.Player
	currentBGM string
	bgmVol     float64
	sfxVol     float64
}

func NewManager(bgmPct, sfxPct int) *Manager {
	ctx := audio.CurrentContext()
	if ctx == nil {
		ctx = audio.NewContext(SampleRate)
	}
	return &Manager{
		ctx:     ctx,
		bgmData: buildAllBGM(),
		sfxData: buildAllSFX(),
		bgmVol:  float64(bgmPct) / 100.0 * 0.65,
		sfxVol:  float64(sfxPct) / 100.0 * 0.85,
	}
}

func (m *Manager) SetVolumes(bgmPct, sfxPct int) {
	if m == nil {
		return
	}
	m.bgmVol = float64(bgmPct) / 100.0 * 0.65
	m.sfxVol = float64(sfxPct) / 100.0 * 0.85
	if m.bgmPlayer != nil {
		m.bgmPlayer.SetVolume(m.bgmVol)
	}
}

func (m *Manager) PlayBGM(name string) {
	if m == nil {
		return
	}
	if m.currentBGM == name && m.bgmPlayer != nil && m.bgmPlayer.IsPlaying() {
		return
	}
	m.StopBGM()
	pcm, ok := m.bgmData[name]
	if !ok || len(pcm) == 0 {
		return
	}
	loop := audio.NewInfiniteLoop(bytes.NewReader(pcm), int64(len(pcm)))
	p, err := m.ctx.NewPlayer(loop)
	if err != nil {
		return
	}
	p.SetVolume(m.bgmVol)
	p.Play()
	m.bgmPlayer = p
	m.currentBGM = name
}

func (m *Manager) StopBGM() {
	if m == nil {
		return
	}
	if m.bgmPlayer != nil {
		m.bgmPlayer.Pause()
		_ = m.bgmPlayer.Close()
		m.bgmPlayer = nil
	}
	m.currentBGM = ""
}

func (m *Manager) PlaySFX(name string) {
	if m == nil || m.sfxVol <= 0.001 {
		return
	}
	pcm, ok := m.sfxData[name]
	if !ok || len(pcm) == 0 {
		return
	}
	p := m.ctx.NewPlayerFromBytes(pcm)
	p.SetVolume(m.sfxVol)
	p.Play()
}
