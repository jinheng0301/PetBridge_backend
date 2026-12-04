package service

import (
	"testing"

	"github.com/jinheng0301/petbridge/internal/model"
)

// Language detection spec 6.1: src_lang is the detected language, and a
// receiver whose native language equals it gets no translation.

func TestSendDetectsSourceLanguage(t *testing.T) {
	e := newChatEnv(t, 2)
	hant := e.seat(t, "hant@example.com", "zh-Hant", "18_plus", 2)

	v, err := e.svc.Send(bg, hant, e.room, text("d1", "where are you going now"))
	if err != nil {
		t.Fatal(err)
	}
	if v.SrcLang != "en" {
		t.Fatalf("text src_lang = %q, want en", v.SrcLang)
	}
	p, err := e.svc.Send(bg, hant, e.room, SendInput{ClientMsgID: "d2", Kind: model.KindPhrase, PhraseID: "good_morning"})
	if err != nil {
		t.Fatal(err)
	}
	if p.SrcLang != "zh-Hant" {
		t.Fatalf("phrase src_lang = %q, want the sender's zh-Hant", p.SrcLang)
	}
}

func TestDeliveriesDetectedSameAsReceiver(t *testing.T) {
	e := newChatEnv(t, 2) // owner is zh-Hans
	hant := e.seat(t, "hant@example.com", "zh-Hant", "18_plus", 2)

	body := "你现在去哪了？快把包还给我！"
	v, err := e.svc.Send(bg, hant, e.room, text("s1", body))
	if err != nil {
		t.Fatal(err)
	}
	if r := e.rows(t, v.ID)[e.owner]; r.status != model.TranslationDone || r.base == nil || *r.base != body {
		t.Fatalf("zh-Hans receiver row %+v, want done with the original", r)
	}
	if c := e.q.calls(); len(c) != 0 {
		t.Fatalf("queued %v, want nothing", c)
	}
}

func TestDeliveriesForeignBetweenSameNative(t *testing.T) {
	e := newChatEnv(t, 2)
	z := e.seat(t, "z@example.com", "zh-Hans", "18_plus", 2)

	v, err := e.svc.Send(bg, e.owner, e.room, text("f1", "see you at the station"))
	if err != nil {
		t.Fatal(err)
	}
	if r := e.rows(t, v.ID)[z]; r.status != model.TranslationPending {
		t.Fatalf("row %+v, want pending", r)
	}
	if c := e.q.calls(); len(c) != 1 || c[0] != v.ID {
		t.Fatalf("queue %v", c)
	}
}

func TestDeliveriesSameLanguageShortLatin(t *testing.T) {
	e := newChatEnv(t, 2)
	z := e.seat(t, "z@example.com", "zh-Hans", "18_plus", 2)

	v, err := e.svc.Send(bg, e.owner, e.room, text("o1", "ok"))
	if err != nil {
		t.Fatal(err)
	}
	if r := e.rows(t, v.ID)[z]; r.status != model.TranslationDone || r.base == nil || *r.base != "ok" {
		t.Fatalf("row %+v, want done", r)
	}
	if c := e.q.calls(); len(c) != 0 {
		t.Fatalf("queued %v, want nothing", c)
	}
}
