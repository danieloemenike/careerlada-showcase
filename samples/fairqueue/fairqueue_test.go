package fairqueue

import (
	"context"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

type link struct{ site string }

func siteOf(l link) string { return l.site }

func TestABusySiteDoesNotHoldUpTheOthers(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var links []link
		for range 172 {
			links = append(links, link{"busy.example"})
		}
		links = append(links, link{"quiet.example"})

		start := time.Now()
		var quietDoneAfter time.Duration
		left := Run(t.Context(), links, 10, 2, siteOf, func(_ context.Context, l link) {
			time.Sleep(time.Second)
			if l.site == "quiet.example" {
				quietDoneAfter = time.Since(start)
			}
		})
		if len(left) != 0 {
			t.Fatalf("%d links were not checked", len(left))
		}
		if quietDoneAfter != time.Second {
			t.Fatalf("the quiet site waited %s behind the busy one", quietDoneAfter)
		}
	})
}

func TestLimitsAreKept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var links []link
		for range 10 {
			links = append(links, link{"a"}, link{"b"}, link{"c"})
		}
		var mu sync.Mutex
		running, most := map[string]int{}, 0
		Run(t.Context(), links, 4, 2, siteOf, func(_ context.Context, l link) {
			mu.Lock()
			running[l.site]++
			if running[l.site] > 2 {
				t.Errorf("%d checks at once on %s", running[l.site], l.site)
			}
			most = max(most, running["a"]+running["b"]+running["c"])
			mu.Unlock()
			time.Sleep(time.Second)
			mu.Lock()
			running[l.site]--
			mu.Unlock()
		})
		if most != 4 {
			t.Errorf("%d checks at once, want 4", most)
		}
	})
}

func TestUnfinishedWorkIsHandedBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 2500*time.Millisecond)
		defer cancel()
		links := make([]link, 10)
		done := 0
		left := Run(ctx, links, 1, 1, siteOf, func(context.Context, link) {
			time.Sleep(time.Second)
			done++
		})
		if done != 3 || len(left) != 7 {
			t.Fatalf("done %d and left %d, want 3 and 7", done, len(left))
		}
	})
}
