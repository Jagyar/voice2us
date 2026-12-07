package main

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Jagyar/voice2us/internal/rdv"
)

// Сервер был недоступен (например, из-за VPN). Как только сеть поменялась,
// проверка выполняется сразу, а не после паузы.
func TestNetworkChangeRechecksServer(t *testing.T) {
	var up atomic.Bool
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !up.Load() {
			http.Error(w, "x", 503)
			return
		}
		w.WriteHeader(200)
	}))
	defer ts.Close()

	var sig atomic.Value
	sig.Store("vpn")
	old := netSignature
	netSignature = func() string { return sig.Load().(string) }
	defer func() { netSignature = old }()

	p := newPresence()
	p.SetClient(rdv.NewClient(ts.URL))
	res := make(chan bool, 8)
	p.onServer = func(ok bool) { res <- ok }
	go p.Run()
	defer p.Stop()

	if ok := <-res; ok {
		t.Fatal("сервер должен быть недоступен")
	}
	up.Store(true)
	sig.Store("no-vpn") // сеть поменялась
	select {
	case ok := <-res:
		if !ok {
			t.Fatal("ожидалось «онлайн»")
		}
	case <-time.After(6 * time.Second): // задолго до downRetry = 10 с
		t.Fatal("после смены сети сервер не перепроверен")
	}
}
