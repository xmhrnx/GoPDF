package pagecache

import (
	"image"
	"testing"
	"testing/synctest"
)

type fakeRenderer struct {
	calls int
	block <-chan struct{}
}

func (f *fakeRenderer) Render(page int, dpi float64) (*image.RGBA, error) {
	f.calls++
	if f.block != nil {
		<-f.block
	}
	return image.NewRGBA(image.Rect(0, 0, int(dpi), page+1)), nil
}

func TestCacheEvictsAndFallsBack(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := &fakeRenderer{}
		var evicted int
		c := New(2, nil, func(image.Image) { evicted++ })
		c.SetRenderer(r, 1)
		for page := range 3 {
			k := Key{1, page, 72}
			c.Get(k)
			synctest.Wait()
			if _, _, ok := c.Get(k); !ok {
				t.Fatalf("page %d never rendered", page)
			}
		}
		if evicted != 1 {
			t.Fatalf("evictions = %d, want 1", evicted)
		}
		if _, _, ok := c.Get(Key{1, 0, 72}); ok {
			t.Fatal("page 0 not evicted")
		}
		_, fb, ok := c.Get(Key{1, 2, 144})
		if ok || fb == nil || fb.Bounds().Dx() != 72 {
			t.Fatalf("fallback = %v, ok %v", fb, ok)
		}
		c.SetRenderer(r, 2)
		if _, fb, _ := c.Get(Key{2, 2, 72}); fb != nil {
			t.Fatal("fallback from an older version")
		}
	})
}

func TestRendererSwitchDiscardsOutstandingWork(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		resume := make(chan struct{})
		old, next := &fakeRenderer{block: resume}, &fakeRenderer{}
		var ready int
		c := New(1, func() { ready++ }, nil)
		c.SetRenderer(old, 1)
		c.Get(Key{1, 0, 72})
		synctest.Wait() // the first page is mid-render
		for page := 1; page <= queueLimit; page++ {
			c.Get(Key{1, page, 72})
		}

		c.SetRenderer(next, 2)
		k := Key{2, 0, 72}
		c.Get(k)
		c.Get(k) // requests for the same page share the work
		close(resume)
		synctest.Wait()
		if old.calls != 1 || next.calls != 1 || ready != 1 {
			t.Fatalf("render calls old=%d new=%d, redraws=%d, want one each", old.calls, next.calls, ready)
		}
		if _, _, ok := c.Get(k); !ok {
			t.Fatal("old queue blocked new request")
		}
	})
}
