package proto

import (
	"context"
	"crypto/rand"
	"net"
	"testing"
	"time"
)

// Состояние микрофона доходит до собеседника и в обе стороны.
func TestPeerMuteState(t *testing.T) {
	ca, _ := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	cb, _ := net.ListenUDP("udp4", &net.UDPAddr{IP: net.IPv4(127, 0, 0, 1)})
	key := make([]byte, 32)
	rand.Read(key)
	a := &Code{Name: "A", Role: RoleA, Key: key, Endpoints: Endpoints{Public: []string{ca.LocalAddr().String()}}}
	b := &Code{Name: "B", Role: RoleB, Endpoints: Endpoints{Public: []string{cb.LocalAddr().String()}}}
	sa, _ := NewSession(ca, a, b)
	sb, _ := NewSession(cb, b, a)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	go sa.Run(ctx)
	go sb.Run(ctx)
	waitEvent(t, sa, EvConnected, 3*time.Second)
	waitEvent(t, sb, EvConnected, 3*time.Second)

	sa.SetMuted(true)
	deadline := time.After(4 * time.Second)
	for {
		select {
		case ev := <-sb.Events():
			if ev.Kind == EvPeerMute && ev.Muted {
				sa.SetMuted(false)
				goto unmuted
			}
		case <-deadline:
			t.Fatal("B не узнал, что у A выключен микрофон")
		}
	}
unmuted:
	deadline = time.After(4 * time.Second)
	for {
		select {
		case ev := <-sb.Events():
			if ev.Kind == EvPeerMute && !ev.Muted {
				return
			}
		case <-deadline:
			t.Fatal("B не узнал, что микрофон снова включён")
		}
	}
}
