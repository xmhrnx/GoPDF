package pagecache

import "image"

const queueLimit = 256

// work drains a burst of requests. Checking for an empty queue and
// relinquishing the worker under the same lock as Get avoids lost wakeups.
func (c *Cache) work() {
	for {
		c.mu.Lock()
		if len(c.queue) == 0 {
			c.working = false
			c.mu.Unlock()
			return
		}
		k, r := c.queue[0], c.renderer
		c.queue = c.queue[1:]
		c.mu.Unlock()

		img, err := r.Render(k.Page, float64(k.DPI))
		if err != nil {
			img = nil
		}
		c.store(k, img)
	}
}

func (c *Cache) store(k Key, img *image.RGBA) {
	var evicted []image.Image
	c.mu.Lock()
	delete(c.pending, k)
	if img == nil || k.Version != c.version || c.renderer == nil {
		c.mu.Unlock()
		return
	}
	c.items[k] = c.order.PushFront(&entry{key: k, img: img})
	for c.order.Len() > c.limit {
		old := c.order.Back().Value.(*entry)
		c.order.Remove(c.order.Back())
		delete(c.items, old.key)
		evicted = append(evicted, old.img)
	}
	c.mu.Unlock()
	if c.onEvict != nil {
		for _, e := range evicted {
			c.onEvict(e)
		}
	}
	if c.onReady != nil {
		c.onReady()
	}
}
