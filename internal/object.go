package internal

import "sync"

type Object struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Value string `json:"value"`
}

var (
	storage = make(map[string]Object)
	mu      sync.RWMutex
)

func AddObject(obj Object) {
	mu.Lock()
	defer mu.Unlock()
	storage[obj.ID] = obj
}

func GetObject(id string) (Object, bool) {
	mu.RLock()
	defer mu.RUnlock()
	obj, exists := storage[id]
	return obj, exists
}
