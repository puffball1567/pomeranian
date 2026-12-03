package cppfrontendtest

import (
	"strconv"
	"strings"
)

type sharedControlAllocation struct {
	value  int64
	strong int
}
type sharedControlModel struct{ allocations []*sharedControlAllocation }

func (m *sharedControlModel) create(value int64) *sharedControlAllocation {
	p := &sharedControlAllocation{value, 1}
	m.allocations = append(m.allocations, p)
	return p
}
func (m *sharedControlModel) retain(p *sharedControlAllocation) *sharedControlAllocation {
	if p != nil {
		p.strong++
	}
	return p
}
func (m *sharedControlModel) release(p *sharedControlAllocation) {
	if p != nil {
		p.strong--
		if p.strong < 0 {
			panic("oracle released an absent logical owner")
		}
	}
}
func sharedControlRead(p *sharedControlAllocation) (int64, int64) {
	if p != nil && p.strong > 0 {
		return p.value, 1
	}
	return 0, 0
}

// Logical strong counts make weak expiration independent of Go GC timing.
// This oracle does not translate KIR or implement the generated runtime.
func handwrittenSharedControl(seed int64) string {
	m := &sharedControlModel{}
	n := seed % 1000
	count := seed % 4
	if count < 0 {
		count = -count
	}
	flag := seed%2 == 0
	trace := int64(0)
	p := m.create(n)
	alias := m.retain(p)
	original, same := p, p
	key := seed % 3
	if key != 0 {
		trace = trace*11 + 8
	}
	switch key {
	case 0:
		local := m.retain(p)
		m.release(p)
		p = nil
		trace = trace*11 + 1
		m.release(local)
		fallthrough
	case 1:
		m.release(alias)
		alias = nil
		trace = trace*11 + 2
	default:
		m.release(p)
		p = nil
		m.release(alias)
		alias = nil
		trace = trace*11 + 3
	}
	phase, phaseOK := sharedControlRead(original)
	m.release(p)
	p = nil
	m.release(alias)
	alias = nil
	_, expiredOK := sharedControlRead(original)
	current := m.create(n + 10)
	var prior, remembered, kept *sharedControlAllocation
	sum := int64(0)
	for i := int64(0); i < count; i++ {
		prior = current
		if i == 0 {
			remembered = prior
			kept = m.retain(current)
		}
		transient := m.retain(current)
		m.release(current)
		current = nil
		_, ok := sharedControlRead(prior)
		sum += ok
		m.release(transient)
		_, ok = sharedControlRead(prior)
		if ok != 0 {
			sum += 10
		} else {
			sum += 100
		}
		current = m.create(n + 20 + i)
		if i%2 == 0 {
			continue
		}
		sum += 1000
	}
	last, lastOK := sharedControlRead(prior)
	saved, savedOK := sharedControlRead(remembered)
	m.release(kept)
	kept = nil
	_, savedAfterOK := sharedControlRead(remembered)
	rebound := m.retain(current)
	for i := int64(0); i < count; i++ {
		m.release(rebound)
		rebound = nil
		if i%2 == 0 {
			rebound = m.create(n + 100 + i)
			continue
		}
	}
	returned := m.retain(rebound)
	var text *sharedControlAllocation
	if flag {
		text = m.retain(returned)
	}
	tries := int64(0)
	gate := m.create(n + 200)
	observer := gate
	for {
		trace = trace*11 + 9
		_, ok := sharedControlRead(observer)
		if ok == 0 {
			break
		}
		m.release(gate)
		gate = nil
		tries++
	}
	var dow *sharedControlAllocation
	j := int64(0)
	for {
		owner := m.create(n + 300 + j)
		dow = owner
		j++
		m.release(owner)
		if j >= count {
			break
		}
	}
	expired := m.create(n)
	m.release(expired)
	callback := func(v int64) int64 {
		owner := m.create(v)
		w := owner
		seen := int64(0)
		for i := 0; i < 2; i++ {
			copy := m.retain(owner)
			m.release(owner)
			owner = nil
			_, seen = sharedControlRead(w)
			if i == 0 {
				owner = m.retain(copy)
				m.release(copy)
				continue
			}
			m.release(copy)
		}
		_, ok := sharedControlRead(w)
		m.release(owner)
		return seen*10 + ok
	}
	var early *sharedControlAllocation
	for i := int64(0); i < 3; i++ {
		owner := m.create(n + i)
		early = owner
		m.release(owner)
		if key == 0 || key == 1 {
			break
		}
	}
	reboundValue, reboundOK := sharedControlRead(rebound)
	currentValue, _ := sharedControlRead(current)
	textValue, textOK := sharedControlRead(text)
	_, doOK := sharedControlRead(dow)
	_, returnedExpiredOK := sharedControlRead(expired)
	_, earlyOK := sharedControlRead(early)
	sameCurrent, sameReturn, sameOriginal, samePrior := int64(0), int64(0), int64(0), int64(0)
	if current == rebound {
		sameCurrent = 1
	}
	if rebound == returned {
		sameReturn = 1
	}
	if original == same {
		sameOriginal = 1
	}
	if original == prior {
		samePrior = 1
	}
	values := []int64{phase, phaseOK, expiredOK, sum, currentValue, last, lastOK, saved, savedOK, savedAfterOK, reboundValue, reboundOK, sameCurrent, sameReturn, tries, trace, j, doOK, returnedExpiredOK, sameOriginal, samePrior, callback(n), callback(-n), earlyOK, textValue, textOK}
	m.release(current)
	m.release(rebound)
	m.release(returned)
	m.release(text)
	for _, allocation := range m.allocations {
		if allocation.strong != 0 {
			panic("oracle retained a logical strong owner")
		}
	}
	formatted := make([]string, len(values))
	for i, v := range values {
		formatted[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(formatted, "|") + "|shared\x00" + strconv.FormatInt(count, 10)
}
