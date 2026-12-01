// Package route finds the shortest road route between two depots (README 2.5.2).
package route

import (
	"container/heap"

	"mergerday/internal/dataset"
)

type edge struct {
	to string
	km int64
}

type pair struct{ a, b string }

type result struct {
	km int64
	ok bool
}

// Graph is the road network. Roads go both ways. A distance is searched once
// per pair of depots and kept for the rest of the run (X-07). A Graph is used
// by one goroutine, like the rest of the engine.
type Graph struct {
	adj      map[string][]edge
	cache    map[pair]result
	searches int
}

// New builds the graph from roads with normalised depot names.
func New(roads []dataset.Road) *Graph {
	g := &Graph{adj: map[string][]edge{}, cache: map[pair]result{}}
	for _, r := range roads {
		g.adj[r.From] = append(g.adj[r.From], edge{r.To, r.Km})
		g.adj[r.To] = append(g.adj[r.To], edge{r.From, r.Km})
	}
	return g
}

// ShortestRoute returns the length of the shortest route between two depots,
// over as many roads as needed. The same depot is 0 km, even when it has no
// road (I-13); ok is false when no route joins two different depots.
func (g *Graph) ShortestRoute(a, b string) (km int64, ok bool) {
	if a == b {
		return 0, true
	}
	key := pair{a, b}
	if b < a {
		key = pair{b, a}
	}
	if r, hit := g.cache[key]; hit {
		return r.km, r.ok
	}
	g.searches++
	r := g.dijkstra(key.a, key.b)
	g.cache[key] = r
	return r.km, r.ok
}

// Searches counts the searches that were not answered from the cache.
func (g *Graph) Searches() int { return g.searches }

func (g *Graph) dijkstra(from, to string) result {
	dist := map[string]int64{from: 0}
	done := map[string]bool{}
	q := &queue{{from, 0}}
	for q.Len() > 0 {
		cur := heap.Pop(q).(item)
		if done[cur.node] {
			continue
		}
		if cur.node == to {
			return result{cur.km, true}
		}
		done[cur.node] = true
		for _, e := range g.adj[cur.node] {
			next := cur.km + e.km
			if d, seen := dist[e.to]; !seen || next < d {
				dist[e.to] = next
				heap.Push(q, item{e.to, next})
			}
		}
	}
	return result{}
}

type item struct {
	node string
	km   int64
}

type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].km < q[j].km }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(item)) }
func (q *queue) Pop() any          { old := *q; it := old[len(old)-1]; *q = old[:len(old)-1]; return it }
