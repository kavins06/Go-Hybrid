package spike

import (
	"testing"
	"time"
)

func TestCertificate(t *testing.T) {
	c := proposed()
	if !c.valid() {
		t.Fatal("proposed code rejected")
	}
	var mutations int
	for i := range 3 {
		for x := range 2 {
			m := c
			m.reads[i][x] = 3 - c.reads[i][0] - c.reads[i][1]
			if m.valid() {
				t.Fatal("undeclared read", i, x)
			}
			for y := range 2 {
				for j := range 3 {
					m = c
					m.enc[i][j][x][y]++
					if m.valid() {
						t.Fatal("encoder", i, j, x, y)
					}
					mutations++
				}
				for j := range 2 {
					m = c
					m.dec[i][j][x][y]++
					if m.valid() {
						t.Fatal("decoder", i, j, x, y)
					}
					mutations++
				}
			}
		}
	}
	t.Logf("%d changed coefficients and 6 disallowed reads rejected", mutations)
}

func TestEveryPair(t *testing.T) {
	c := proposed()
	d, want := input(4096)
	var rows [3]reply
	for i, r := range c.reads {
		rows[i] = c.encode(i, reduce(d[r[0]]), reduce(d[r[1]]))
	}
	for _, a := range rows {
		for _, b := range rows {
			ch := make(chan reply, 3)
			ch <- a
			ch <- b
			got, ok := c.receive(ch)
			if ok != (a.id != b.id) || ok && got != want {
				t.Fatal(a, b, got, want)
			}
		}
		ch := make(chan reply, 3)
		ch <- a
		close(ch)
		if _, ok := c.receive(ch); ok {
			t.Fatal("early publication")
		}
		for _, id := range []int{-1, 3} {
			if _, ok := c.decode(a, reply{id: id}); ok {
				t.Fatal("invalid worker ID")
			}
		}
	}
	empty := make(chan reply)
	close(empty)
	if _, ok := c.receive(empty); ok {
		t.Fatal("empty channel")
	}
}

func TestConcurrent(t *testing.T) {
	c := proposed()
	for _, n := range []int{0, 1, 8192} {
		d, want := input(n)
		for m := range 3 {
			for id := -1; id < 3; id++ {
				got, tm := trial(&c, method(m), d, id, time.Millisecond)
				if got != want || tm.ready > tm.joined {
					t.Fatal(n, m, id, got, want, tm)
				}
			}
		}
	}
}
