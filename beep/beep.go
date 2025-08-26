package beep

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/hajimehoshi/ebiten/v2/audio"
)

const sampleRate = 44100

type Beeper struct {
	ctx             *audio.Context
	player          *audio.Player
	cur, target     float64 // 現在音量, 目標音量 (0.0..1.0)
	attack, release float64 // 1フレームあたりの音量増減 (60FPS前提)
	maxVol          float64 // 実効最大音量 (耳に優しく)
}

func NewBeeper(freq float64) *Beeper {
	ctx := audio.NewContext(sampleRate)

	// 0.1秒の方形波を生成して無限ループ
	pcm := genSquarePCM(freq, 0.1)
	loop := audio.NewInfiniteLoop(bytes.NewReader(pcm), int64(len(pcm)))
	p, err := ctx.NewPlayer(loop)
	if err != nil {
		panic(err)
	}

	b := &Beeper{
		ctx:    ctx,
		player: p,
		cur:    0,
		target: 0,
		// 60FPS想定のフェード速度。好みで調整
		attack:  0.15, // 1フレームで+0.15（約7フレで全開）
		release: 0.20, // 1フレームで-0.20（約5フレで無音）
		maxVol:  0.25, // 実効最大音量（でかすぎると耳が死ぬ）
	}
	// 常時再生。音量0でスタート
	p.SetVolume(0)
	p.Play()
	return b
}

// ST>0 の間は on=true、0なら on=false を渡すだけ
func (b *Beeper) Beep(on bool) {
	if on {
		b.target = b.maxVol
	} else {
		b.target = 0
	}
}

// 毎フレーム呼ぶ（EbitenのUpdate内）
func (b *Beeper) UpdateFade() {
	step := b.release
	if b.target > b.cur {
		step = b.attack
	}
	// cur -> target へクリップ付きで寄せる
	if b.cur < b.target {
		b.cur += step
		if b.cur > b.target {
			b.cur = b.target
		}
	} else if b.cur > b.target {
		b.cur -= step
		if b.cur < b.target {
			b.cur = b.target
		}
	}
	b.player.SetVolume(b.cur)
}

func genSquarePCM(freq float64, seconds float64) []byte {
	n := int(float64(sampleRate) * seconds)
	buf := make([]byte, n*2)
	period := float64(sampleRate) / freq
	amp := int16(12000)

	for i := 0; i < n; i++ {
		phase := math.Mod(float64(i), period)
		var v int16
		if phase < period/2 {
			v = amp
		} else {
			v = -amp
		}
		binary.LittleEndian.PutUint16(buf[i*2:], uint16(v))
	}
	return buf
}
