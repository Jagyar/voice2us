package audio

import "math"

// Tone — сигнал вызова, который проигрывается вместо звука разговора.
type Tone int32

const (
	ToneNone     Tone = iota
	ToneIncoming      // мелодия входящего звонка
	ToneRingback      // гудки «звоним…» у вызывающего
)

const toneAmp = 0.25

// toneSample возвращает отсчёт сигнала kind в позиции pos (в отсчётах при
// SampleRate) в диапазоне -1..1. Чистая функция — удобно проверять тестом.
func toneSample(kind Tone, pos int) float64 {
	t := float64(pos) / SampleRate
	switch kind {
	case ToneRingback:
		// 425 Гц: 1 с звук, 3 с пауза.
		ph := math.Mod(t, 4)
		if ph >= 1 {
			return 0
		}
		return envelope(ph, 1) * math.Sin(2*math.Pi*425*t)
	case ToneIncoming:
		// Два раза «ми-до» и пауза до 3 секунд.
		ph := math.Mod(t, 3)
		const note = 0.18
		idx := int(ph / note)
		if idx >= 4 {
			return 0
		}
		f := 659.25
		if idx%2 == 1 {
			f = 523.25
		}
		return envelope(ph-float64(idx)*note, note) * math.Sin(2*math.Pi*f*t)
	}
	return 0
}

// envelope — плавное нарастание и затухание, чтобы не щёлкало.
func envelope(t, length float64) float64 {
	const fade = 0.01
	switch {
	case t < fade:
		return t / fade
	case t > length-fade:
		return math.Max(0, (length-t)/fade)
	}
	return 1
}
