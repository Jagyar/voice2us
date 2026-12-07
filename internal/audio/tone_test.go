package audio

import "testing"

func TestToneShape(t *testing.T) {
	peak := func(kind Tone, from, to float64) float64 {
		m := 0.0
		for i := int(from * SampleRate); i < int(to*SampleRate); i++ {
			if v := toneSample(kind, i); v > m {
				m = v
			} else if -v > m {
				m = -v
			}
		}
		return m
	}
	if peak(ToneRingback, 0.2, 0.8) < 0.9 || peak(ToneRingback, 1.2, 3.9) != 0 {
		t.Fatal("гудок: 1 с звук, затем пауза")
	}
	if peak(ToneIncoming, 0.02, 0.15) < 0.9 || peak(ToneIncoming, 1.0, 2.9) != 0 {
		t.Fatal("мелодия: нотки в начале, потом пауза")
	}
	if toneSample(ToneNone, 100) != 0 {
		t.Fatal("без сигнала тишина")
	}
	if peak(ToneRingback, 3.99, 4.0) > 0.2 { // шов периода без щелчка
		t.Fatal("затухание в конце периода")
	}
}
