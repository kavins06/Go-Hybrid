package spike

import (
	"math/rand"
	"sync"
	"time"
)

type method int

const (
	direct method = iota
	coded
	doubled
)

var names = [3]string{"direct", "coded", "doubled"}

type data [3][]pair

func input(n int) (data, pair) {
	var shards data
	var want pair
	rng := rand.New(rand.NewSource(5651))
	for i := range shards {
		shards[i] = make([]pair, n)
		for j := range shards[i] {
			p := pair{rng.Uint32(), rng.Uint32()}
			shards[i][j] = p
			want.x += p.x
			want.y += p.y
		}
	}
	return shards, want
}
func reduce(v []pair) pair {
	var sum pair
	for _, p := range v {
		sum = sum.add(p)
	}
	return sum
}

type two struct {
	id int
	v  [2]pair
}
type timing struct{ ready, joined time.Duration }

func send(wg *sync.WaitGroup, c *code, id int, left, right []pair, sleep time.Duration,
	small chan<- reply, large chan<- two) {
	defer wg.Done()
	if sleep > 0 {
		time.Sleep(sleep)
	}
	a := reduce(left)
	if right == nil {
		small <- reply{id, a}
		return
	}
	b := reduce(right)
	if large != nil {
		large <- two{id, [2]pair{a, b}}
		return
	}
	small <- c.encode(id, a, b)
}

// Only the two assigned slices are passed to each redundant worker.
// The collector decides without consulting the original data.
func trial(c *code, mode method, d data, late int, delay time.Duration) (pair, timing) {
	start := time.Now()
	var small chan reply
	var large chan two
	if mode == doubled {
		large = make(chan two, 3)
	} else {
		small = make(chan reply, 3)
	}
	var wg sync.WaitGroup
	wg.Add(3)
	for id := range 3 {
		l, r := d[id], []pair(nil)
		if mode != direct {
			idx := c.reads[id]
			l, r = d[idx[0]], d[idx[1]]
		}
		var pause time.Duration
		if late == id {
			pause = delay
		}
		go send(&wg, c, id, l, r, pause, small, large)
	}
	var got pair
	switch mode {
	case direct:
		for range 3 {
			got = got.add((<-small).v)
		}
	case coded:
		var ok bool
		got, ok = c.receive(small)
		if !ok {
			panic("bad replies")
		}
	case doubled:
		var seen [3]bool
		for range 2 {
			m := <-large
			for k, shard := range c.reads[m.id] {
				if !seen[shard] {
					got = got.add(m.v[k])
					seen[shard] = true
				}
			}
		}
		if seen != ([3]bool{true, true, true}) {
			panic("missing shard")
		}
	}
	ready := time.Since(start)
	if mode == coded {
		<-small
	}
	if mode == doubled {
		<-large
	}
	wg.Wait()
	return got, timing{ready, time.Since(start)}
}
