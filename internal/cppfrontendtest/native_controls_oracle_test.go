package cppfrontendtest

import (
	"strconv"
	"strings"
)

type nativeControlResource struct {
	value  int64
	active bool
}
type nativeControlModel struct{ live, created, released int64 }

func (m *nativeControlModel) create(value int64) *nativeControlResource {
	m.live++
	m.created++
	return &nativeControlResource{value, true}
}
func (m *nativeControlModel) release(p *nativeControlResource) {
	if p == nil || !p.active {
		panic("oracle released a moved native resource")
	}
	p.active = false
	m.live--
	m.released++
}

// Logical resource destruction is modeled explicitly, independently of Go GC.
// Moves transfer a resource; they do not create an additional native resource.
func handwrittenNativeControl(seed int64) (string, int64) {
	m := &nativeControlModel{}
	n := seed % 1000
	count := seed % 4
	if count < 0 {
		count = -count
	}
	flag := seed%2 == 0
	trace := int64(0)
	r := m.create(n)
	i := int64(0)
	for i < count {
		old := r
		r = m.create(old.value + i + 1)
		trace = trace*17 + m.live
		if i%2 == 0 {
			i++
			m.release(old)
			continue
		}
		r.value += i
		i++
		m.release(old)
		if seed%3 == 0 {
			break
		}
	}
	s := m.create(n + 20)
	for j := int64(0); j < count; j++ {
		old := s
		s = m.create(old.value + 2)
		scratch := m.create(n + j + 200)
		s.value += scratch.value % 5
		trace = trace*17 + m.live
		m.release(scratch)
		if j%2 != 0 {
			s.value += 3
		}
		m.release(old)
	}
	d := m.create(n + 40)
	for j := int64(0); ; {
		old := d
		d = m.create(old.value + 3)
		j++
		m.release(old)
		if j >= count {
			break
		}
	}
	a, b := m.create(n+50), m.create(n+60)
	picked := b
	if seed%3 == 0 {
		picked = a
		m.release(b)
	} else {
		m.release(a)
	}
	switched := m.create(n + 60)
	key := seed % 3
	if key != 0 {
		trace = trace*17 + m.live + 8
	}

	if key == 0 {
		old := switched
		trace = trace*17 + m.live
		m.release(old)
		switched = nil
	}
	label := int64(2)
	if (n+60)%2 == 0 {
		label = 1
	}
	value := n + 80
	if key == 0 || key == label {
		value = n + 70
	}
	fresh := m.create(value)
	if switched != nil {
		m.release(switched)
	}
	switched = fresh
	trace = trace*17 + m.live
	argument := m.create(n + 90)
	stopped := argument.value + 12
	if count > 0 && flag {
		stopped = argument.value + 11
	}
	m.release(argument)
	c := m.create(n + 100)
	broken := int64(-1)
	if count > 0 {
		broken = c.value
	}
	m.release(c)
	gate := m.create(count)
	tries := int64(0)
	for {
		trace = trace*17 + m.live
		if gate.value <= 0 {
			break
		}
		gate.value--
		tries++
	}
	m.release(gate)
	liveAfterGuard := m.live
	callback := func(value int64) int64 {
		p := m.create(value)
		for j := 0; j < 3; j++ {
			old := p
			p = m.create(old.value + 1)
			m.release(old)
		}
		result := p.value
		m.release(p)
		return result
	}
	first, second := callback(n), callback(-n)
	values := []int64{r.value, s.value, d.value, picked.value, switched.value, stopped, broken, count, tries, trace, liveAfterGuard, first, second, m.created, m.released, m.live, r.value + s.value}
	formatted := make([]string, len(values))
	for i, v := range values {
		formatted[i] = strconv.FormatInt(v, 10)
	}
	result := strings.Join(formatted, "|") + "|native\x00" + strconv.FormatInt(count, 10)
	for _, p := range []*nativeControlResource{r, s, d, picked, switched} {
		m.release(p)
	}
	if m.live != 0 || m.created != m.released {
		panic("oracle retained a native resource")
	}
	return result, m.created
}
