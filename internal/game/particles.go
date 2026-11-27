package game

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/KeatonSu/knight-odyssey-go/internal/ui"
)

type Particle struct {
	X, Y   float64
	VX, VY float64
	Size   float32
	Col    color.RGBA
	Life   int
	Max    int
	Grav   float64
}

type Afterimage struct {
	X, Y        float64
	FacingRight bool
	Img         *ebiten.Image
	Life        int
	Max         int
	Col         color.RGBA
}

type Popup struct {
	X, Y float64
	Text string
	Col  color.RGBA
	Life int
}

type VFX struct {
	Particles   []Particle
	Afterimages []Afterimage
	Popups      []Popup
}

func (v *VFX) Burst(x, y float64, count int, col color.RGBA, speed, grav float64) {
	for i := 0; i < count; i++ {
		angle := float64(i) * (6.283185 / float64(count))
		// Deterministic pseudo-variation without rand allocation overhead.
		spd := speed * (0.55 + float64((i*37)%100)/140.0)
		vx := spd * cosFast(angle)
		vy := spd*sinFast(angle) - 0.6
		v.Particles = append(v.Particles, Particle{
			X: x, Y: y, VX: vx, VY: vy,
			Size: float32(2 + i%2),
			Col:  col, Life: 18 + (i*5)%14, Max: 32, Grav: grav,
		})
	}
}

func (v *VFX) AddPopup(x, y float64, text string, col color.RGBA) {
	v.Popups = append(v.Popups, Popup{X: x, Y: y, Text: text, Col: col, Life: 42})
}

func (v *VFX) AddAfterimage(x, y float64, facingRight bool, img *ebiten.Image, col color.RGBA) {
	v.Afterimages = append(v.Afterimages, Afterimage{
		X: x, Y: y, FacingRight: facingRight, Img: img, Life: 12, Max: 12, Col: col,
	})
}

func (v *VFX) Update() {
	ps := v.Particles[:0]
	for i := range v.Particles {
		p := &v.Particles[i]
		p.X += p.VX
		p.Y += p.VY
		p.VY += p.Grav
		p.Life--
		if p.Life > 0 {
			ps = append(ps, *p)
		}
	}
	v.Particles = ps

	ais := v.Afterimages[:0]
	for i := range v.Afterimages {
		a := &v.Afterimages[i]
		a.Life--
		if a.Life > 0 {
			ais = append(ais, *a)
		}
	}
	v.Afterimages = ais

	pops := v.Popups[:0]
	for i := range v.Popups {
		p := &v.Popups[i]
		p.Y -= 0.45
		p.Life--
		if p.Life > 0 {
			pops = append(pops, *p)
		}
	}
	v.Popups = pops
}

func (v *VFX) Draw(screen *ebiten.Image, camX, camY float64) {
	for i := range v.Afterimages {
		a := &v.Afterimages[i]
		if a.Img == nil {
			continue
		}
		alpha := float32(a.Life) / float32(a.Max) * 0.55
		op := &ebiten.DrawImageOptions{}
		if !a.FacingRight {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(float64(a.Img.Bounds().Dx()), 0)
		}
		op.GeoM.Translate(a.X-camX, a.Y-camY)
		op.ColorScale.Scale(float32(a.Col.R)/255, float32(a.Col.G)/255, float32(a.Col.B)/255, alpha)
		screen.DrawImage(a.Img, op)
	}
	for i := range v.Particles {
		p := &v.Particles[i]
		c := p.Col
		c.A = uint8(float64(p.Col.A) * float64(p.Life) / float64(p.Max))
		vector.FillRect(screen, float32(p.X-camX), float32(p.Y-camY), p.Size, p.Size, c, false)
	}
	for i := range v.Popups {
		p := &v.Popups[i]
		c := p.Col
		if p.Life < 12 {
			c.A = uint8(p.Life * 20)
		}
		ui.DrawTextCentered(screen, p.Text, p.X-camX, p.Y-camY, 1, c)
	}
}

func sinFast(rad float64) float64 {
	// Taylor-free exact math via standard loop-safe wrapper.
	return sinStd(rad)
}

func cosFast(rad float64) float64 {
	return cosStd(rad)
}
