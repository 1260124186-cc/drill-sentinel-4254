package id

import (
	"fmt"
	"sync"
)

type Generator struct {
	mu     sync.Mutex
	prefix string
	next   int
}

func New(prefix string) *Generator { return &Generator{prefix: prefix, next: 1} }
func (g *Generator) Next(kind string) string {
	g.mu.Lock()
	defer g.mu.Unlock()
	value := fmt.Sprintf("%s-%s-%03d", g.prefix, kind, g.next)
	g.next++
	return value
}
