package controller

import (
	"context"
	"fmt"
	"testing"
	"time"

	"my-tools/tools/vocab/dictionary"
)

func BenchmarkVocabPage(b *testing.B) {
	for _, count := range []int{1000, 10000} {
		b.Run(fmt.Sprintf("entries=%d", count), func(b *testing.B) {
			en, _ := makeAdapters()
			env := newTestEnv(b, en)
			b.StopTimer()
			seed := entrySeed(en.ID())
			for i := range count {
				if _, err := env.store.Create(context.Background(), seed(i)); err != nil {
					b.Fatal(err)
				}
			}
			registry, err := dictionary.NewRegistry(en)
			if err != nil {
				b.Fatal(err)
			}
			ctrl, err := NewController(context.Background(), env.store, registry)
			if err != nil {
				b.Fatal(err)
			}
			b.Cleanup(func() { _ = ctrl.Close() })
			b.StartTimer()

			b.Run("Open", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					c, err := NewController(context.Background(), env.store, registry)
					if err != nil {
						b.Fatal(err)
					}
					_ = c.Close()
				}
			})
			b.Run("Search", func(b *testing.B) {
				b.ReportAllocs()
				for i := 0; b.Loop(); i++ {
					if i%2 == 0 {
						ctrl.SetQuery("word1")
					} else {
						ctrl.SetQuery("")
					}
				}
			})
			b.Run("State", func(b *testing.B) {
				b.ReportAllocs()
				for b.Loop() {
					_ = ctrl.State()
				}
			})
		})
	}
}

func entrySeed(adapterID string) func(int) Entry {
	base := time.Now().Add(-time.Duration(100000) * time.Minute)
	return func(i int) Entry {
		index := fmt.Sprintf("%d", i)
		return Entry{
			Term:        "word" + index,
			Phonetic:    "/w" + index + "/",
			Definitions: []Definition{{PartOfSpeech: "noun", Meaning: "meaning " + index}},
			Examples:    []string{"example " + index},
			AdapterID:   adapterID,
			LookedUpAt:  base.Add(time.Duration(i) * time.Minute),
		}
	}
}
