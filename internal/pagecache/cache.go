package pagecache

import (
	"container/list"
	"image"
	"sync"
)

// Renderer draws a page; *pdf.Renderer satisfies it.
type Renderer interface {
	Render(page int, dpi float64) (*image.RGBA, error)
}

// Cache holds up to a fixed number of rendered pages, evicting the least
// recently used, and renders missing ones in the background.
type Cache struct {
	mu       sync.Mutex
	limit    int
	items    map[Key]*list.Element
	order    *list.List // front = most recently used
	pending  map[Key]bool
	queue    []Key
	working  bool
	onReady  func()
	onEvict  func(image.Image)
	renderer Renderer
	version  int
}

type entry struct {
	key Key
	img image.Image
}

// New returns a cache of at most limit images. onReady runs on the
// rendering goroutine after each image is stored (to request a redraw);
// onEvict runs for each image dropped (to release GPU uploads).
func New(limit int, onReady func(), onEvict func(image.Image)) *Cache {
	return &Cache{
		limit: limit, items: map[Key]*list.Element{}, order: list.New(),
		pending: map[Key]bool{}, onReady: onReady, onEvict: onEvict,
	}
}

// SetRenderer switches to a new document version. Queued work for older
// versions is skipped.
func (c *Cache) SetRenderer(r Renderer, version int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.version != version || r == nil {
		// Free queue space immediately, even if a render is still running.
		for _, k := range c.queue {
			delete(c.pending, k)
		}
		c.queue = nil
	}
	c.renderer, c.version = r, version
}

// Get returns the image for k, queueing it for rendering when absent. ok
// is false until it is ready; fallback is the closest image of the same
// page at another resolution, to show meanwhile (may be nil).
func (c *Cache) Get(k Key) (img image.Image, fallback image.Image, ok bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if el, hit := c.items[k]; hit {
		c.order.MoveToFront(el)
		return el.Value.(*entry).img, nil, true
	}
	if !c.pending[k] && c.renderer != nil && k.Version == c.version && len(c.queue) < queueLimit {
		c.pending[k] = true
		c.queue = append(c.queue, k)
		if !c.working {
			c.working = true
			go c.work()
		}
	}
	return nil, c.closest(k), false
}

func (c *Cache) closest(k Key) image.Image {
	var best *entry
	for el := c.order.Front(); el != nil; el = el.Next() {
		e := el.Value.(*entry)
		if e.key.Page != k.Page || e.key.Version != k.Version {
			continue
		}
		if best == nil || abs(e.key.DPI-k.DPI) < abs(best.key.DPI-k.DPI) {
			best = e
		}
	}
	if best == nil {
		return nil
	}
	return best.img
}

func abs(v int) int { return max(v, -v) }
