package main

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"github.com/Jagyar/voice2us/internal/update"
)

func walk(o fyne.CanvasObject, depth int, f func(fyne.CanvasObject, int)) {
	f(o, depth)
	switch c := o.(type) {
	case *fyne.Container:
		for _, x := range c.Objects {
			walk(x, depth+1, f)
		}
	}
}

// Окно открывается без прокрутки по ширине даже при самых длинных надписях.
func TestWindowNeverWiderThanDefault(t *testing.T) {
	a := test.NewApp()
	a.Settings().SetTheme(newAppTheme())
	w := a.NewWindow("x")
	s := newAppState(a, w)
	s.engine = nil
	s.buildUI()
	s.pres = newPresence()
	s.friends = []*friend{{ID: "1", Name: "Аня"}, {ID: "2", Name: "Борис"}}
	s.serverKnown, s.serverOK = true, false // «сервер недоступен — звонок напрямую»
	s.renderFriends()
	s.updateTag = "v2.3.1"
	s.updateFooter()
	body := w.Content().(*container.Scroll).Content
	walk(body, 0, func(o fyne.CanvasObject, d int) {
		if acc, ok := o.(*widget.Accordion); ok {
			acc.OpenAll()
		}
	})
	long := "Очень длинное сообщение об ошибке, которое должно переноситься на несколько строк, а не раздвигать окно"
	s.setStatus(long)
	s.updateResult.SetText(long)
	s.showUpdateBanner(&update.Release{Tag: "v10.20.30", URL: "https://x"})
	s.updateFooter()
	if w := body.MinSize().Width; w > 420 {
		walk(body, 0, func(o fyne.CanvasObject, d int) {
			if o.MinSize().Width > 400 {
				t.Logf("%*s%T %v", d*2, "", o, o.MinSize())
			}
		})
		t.Fatalf("содержимое шире окна по умолчанию: %.0f > 420", w)
	}
}
