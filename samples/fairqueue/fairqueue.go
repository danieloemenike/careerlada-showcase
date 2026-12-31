// Package fairqueue runs work for many sites at once without letting one slow
// site hold every worker.
package fairqueue

import (
	"context"
	"sync"
)

// Run calls do for every item. At most workers calls run at once, and at most
// perSite of them for the same site. It returns the items it had not started
// when ctx ended, so the caller can try them again later.
func Run[T any](ctx context.Context, items []T, workers, perSite int, siteOf func(T) string, do func(context.Context, T)) []T {
	var (
		mu       sync.Mutex
		leftOver []T
		wg       sync.WaitGroup
		slots    = make(chan struct{}, workers)
	)
	for _, queue := range bySite(items, siteOf) {
		for range min(perSite, len(queue)) {
			wg.Go(func() {
				for item := range queue {
					if !takeSlot(ctx, slots) {
						mu.Lock()
						leftOver = append(leftOver, item)
						mu.Unlock()
						continue
					}
					do(ctx, item)
					<-slots
				}
			})
		}
	}
	wg.Wait()
	return leftOver
}

// takeSlot waits for a free worker. It reports false once ctx has ended.
func takeSlot(ctx context.Context, slots chan struct{}) bool {
	if ctx.Err() != nil {
		return false
	}
	select {
	case slots <- struct{}{}:
		return true
	case <-ctx.Done():
		return false
	}
}

// bySite puts each site's items in a filled, closed queue, keeping their order.
func bySite[T any](items []T, siteOf func(T) string) map[string]chan T {
	groups := map[string][]T{}
	for _, item := range items {
		site := siteOf(item)
		groups[site] = append(groups[site], item)
	}
	queues := make(map[string]chan T, len(groups))
	for site, group := range groups {
		queue := make(chan T, len(group))
		for _, item := range group {
			queue <- item
		}
		close(queue)
		queues[site] = queue
	}
	return queues
}
