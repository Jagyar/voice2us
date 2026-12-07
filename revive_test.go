package main

import (
	"testing"
	"time"

	"fyne.io/fyne/v2/test"

	"github.com/Jagyar/voice2us/internal/proto"
)

// Восстановление связи: приглашение со знанием старого ключа обновляет
// существующую запись (имя и место сохраняются), а подделка — нет.
func TestReviveFriend(t *testing.T) {
	oldKey := make([]byte, 32)
	oldKey[0] = 1
	newKey := make([]byte, 32)
	newKey[0] = 2

	mk := func() *appState {
		s := &appState{prefs: test.NewApp().Preferences()}
		s.friends = []*friend{
			{ID: "x", Name: "Первый"},
			{ID: idOf(oldKey), Name: "Вася (моё имя)", Role: proto.RoleB, Key: oldKey},
		}
		return s
	}

	// Мы — принимающая сторона, друг прислал верное подтверждение.
	s := mk()
	s.myCode = &proto.Code{Role: proto.RoleB, Name: "я"}
	s.peerCode = &proto.Code{Role: proto.RoleA, Name: "Вася", Key: newKey,
		ReviveID: idOf(oldKey), ReviveProof: reviveProof(oldKey, newKey)}
	old := s.reviveTarget()
	if old == nil || old.Name != "Вася (моё имя)" {
		t.Fatalf("запись для оживления не найдена: %v", old)
	}
	nf := rememberConnection(s.myCode, s.peerCode, "")
	s.reviveFriend(old, nf)
	if len(s.friends) != 2 || s.friends[1].ID != nf.ID || s.friends[1].Name != "Вася (моё имя)" {
		t.Fatalf("запись должна замениться на месте: %+v", s.friends)
	}

	// Подделка: подтверждение не от того ключа.
	s = mk()
	s.myCode = &proto.Code{Role: proto.RoleB}
	s.peerCode = &proto.Code{Role: proto.RoleA, Key: newKey,
		ReviveID: idOf(oldKey), ReviveProof: reviveProof(newKey, newKey)}
	if s.reviveTarget() != nil {
		t.Fatal("поддельное подтверждение принято")
	}
	// Незнакомый id — просто новый друг.
	s.peerCode.ReviveID = "nope"
	if s.reviveTarget() != nil {
		t.Fatal("неизвестный id")
	}

	// Мы приглашали сами: указанный нами id применяется.
	s = mk()
	s.myCode = &proto.Code{Role: proto.RoleA, Key: newKey, ReviveID: idOf(oldKey)}
	s.peerCode = &proto.Code{Role: proto.RoleB}
	if s.reviveTarget() == nil {
		t.Fatal("своё приглашение не оживило запись")
	}
}

// Экран разговора не должен быть шире главного: иначе окно получает
// горизонтальную прокрутку (и ширина «прыгает»).
func TestCallScreenFitsWindow(t *testing.T) {
	a := test.NewApp()
	a.Settings().SetTheme(newAppTheme())
	w := a.NewWindow("x")
	s := newAppState(a, w)
	s.engine = nil
	s.buildUI()

	const avail = 420 - 2*16 // ширина окна минус поля
	s.pres = newPresence()
	s.friends = []*friend{{ID: "1", Name: "Очень-очень-длинное-имя-друга-без-пробелов-для-проверки"}}
	s.renderFriends()
	s.inv = &invite{phrase: "K7QM2-XPD9T", until: time.Now().Add(time.Minute), ready: true,
		cancel: func() {}, show: func() {}}
	s.renderInviteStrip()
	main := s.mainTop.MinSize().Width
	for _, name := range []string{"Аня", "Очень-очень-длинное-имя-друга-без-пробелов-для-проверки"} {
		s.showCall(name)
		s.rtt = 24
		s.updateCallStatus()
		s.callStatus.SetText("Связь прервалась — переподключаемся…")
		s.setMuted(true)
		if got := s.callTop.MinSize().Width; got > avail {
			t.Errorf("экран разговора (%q) шире окна: %.0f > %d", name, got, avail)
		}
		s.setMuted(false)
	}
	if main > avail {
		t.Errorf("главный экран шире окна: %.0f > %d", main, avail)
	}
}

func TestAgoText(t *testing.T) {
	for d, want := range map[time.Duration]string{
		10 * time.Second: "только что", 5 * time.Minute: "5 мин назад",
		3 * time.Hour: "3 ч назад", 72 * time.Hour: "3 дн. назад",
	} {
		if got := agoText(d); got != want {
			t.Errorf("%v: %q != %q", d, got, want)
		}
	}
}
