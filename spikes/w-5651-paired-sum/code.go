// Package spike models a proposed lowering. It does not modify Hybrid.
package spike

type pair struct{ x, y uint32 }

func (a pair) add(b pair) pair { return pair{a.x + b.x, a.y + b.y} }

// Every arithmetic operation in this file is modulo 2^32.
type mat [2][2]uint32

func (a mat) apply(v pair) pair {
	return pair{a[0][0]*v.x + a[0][1]*v.y, a[1][0]*v.x + a[1][1]*v.y}
}

type code struct {
	reads [3][2]int
	enc   [3][3]mat // worker, shard
	dec   [3][2]mat // ordered worker pair (01, 02, 12), position
}

func proposed() code {
	I := mat{{1, 0}, {0, 1}}
	T := mat{{0, ^uint32(0)}, {1, 1}}
	S := mat{{1, 1}, {^uint32(0), 0}}
	return code{
		reads: [3][2]int{{0, 1}, {1, 2}, {0, 2}},
		enc:   [3][3]mat{{I, T, {}}, {{}, S, I}, {T, {}, I}},
		dec:   [3][2]mat{{I, I}, {S, I}, {T, S}},
	}
}

// Check all 2 x 6 entries of each composed decoder against [I I I].
// Checking a matrix identity is sufficient only for this linear representation.
func (c code) valid() bool {
	for w, r := range [3][2]int{{0, 1}, {1, 2}, {0, 2}} {
		if c.reads[w] != r || c.enc[w][3-r[0]-r[1]] != (mat{}) {
			return false
		}
	}
	for k, workers := range [3][2]int{{0, 1}, {0, 2}, {1, 2}} {
		for shard := range 3 {
			for i := range 2 {
				for j := range 2 {
					var sum uint32
					for pos, w := range workers {
						for t := range 2 {
							sum += c.dec[k][pos][i][t] * c.enc[w][shard][t][j]
						}
					}
					var want uint32
					if i == j {
						want = 1
					}
					if sum != want {
						return false
					}
				}
			}
		}
	}
	return true
}

type reply struct {
	id int
	v  pair
}

func (c *code) encode(id int, left, right pair) reply {
	r := c.reads[id]
	return reply{id, c.enc[id][r[0]].apply(left).add(c.enc[id][r[1]].apply(right))}
}
func (c *code) decode(a, b reply) (pair, bool) {
	if a.id > b.id {
		a, b = b, a
	}
	if a.id < 0 || b.id > 2 || a.id == b.id {
		return pair{}, false
	}
	row := c.dec[a.id+b.id-1]
	return row[0].apply(a.v).add(row[1].apply(b.v)), true
}
func (c *code) receive(ch <-chan reply) (pair, bool) {
	a, ok := <-ch
	if !ok {
		return pair{}, false
	}
	b, ok := <-ch
	if !ok {
		return pair{}, false
	}
	return c.decode(a, b)
}
