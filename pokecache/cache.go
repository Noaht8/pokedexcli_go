package pokecache

//Cache store raw byte by keys
type Cache struct {
	link map[string][]byte
}

func NewCache() *Cache {
	return &Cache {
		link: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.link[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	val, ok := c.link[key]

	return val, ok
}

