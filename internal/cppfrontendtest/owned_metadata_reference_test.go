package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenOwnedMetadata(seed int64) string {
	n := seed % 1000
	flag := n%2 == 0
	r, s := projectionReferenceFresh(n), projectionReferenceFresh(n+10)
	beforeTag, oldLabel, oldData, oldMetaText, oldMetaOK := r.tag, r.label, r.data, r.metaText, r.metaOK
	oldItems := append([]int64(nil), r.items...)
	oldMap := map[string]int64{}
	for k, v := range r.lookup {
		oldMap[k] = v
	}
	update := func(v *projectionReferenceResource, delta int64) int64 {
		v.tag += delta
		v.label += "|" + strconv.FormatInt(delta, 10)
		v.data[0] += delta
		v.metaOK = !v.metaOK
		v.metaText += "|" + strconv.FormatInt(v.tag, 10)
		v.items = append(v.items, v.tag)
		v.lookup["key\x00"] = v.tag
		return v.tag
	}
	first, second := update(&r, 3), update(&r, 4)
	var chosen int64
	if flag {
		chosen = update(&r, 5)
	} else {
		chosen = update(&s, 6)
	}
	predicate, fallback := int64(0), int64(0)
	if flag {
		if update(&r, 7) > 0 {
			predicate = 1
		}
		fallback = 1
	} else {
		if update(&s, 8) > 0 {
			fallback = 1
		}
	}
	trace := int64(0)
	index := func(v int64) int64 { trace = trace*11 + v; return v % 2 }
	value := func(v int64) int64 { trace = trace*11 + v; return v }
	i := index(1)
	rhs := value(2)
	r.data[i] = rhs
	i = index(3)
	rhs = value(4)
	r.data[i] += rhs
	i = index(5)
	rhs = value(6)
	r.data[i] ^= rhs
	r.owner += r.tag
	r.tag += r.owner
	r.label = oldLabel
	if !flag {
		r.label = s.label
	}
	s.tag += 100
	oldOK, newOK := int64(0), int64(0)
	if oldMetaOK {
		oldOK = 1
	}
	if r.metaOK {
		newOK = 1
	}
	values := []int64{beforeTag, first, second, chosen, predicate, fallback, oldData[0], oldData[1], r.tag, r.owner, r.second, r.data[0], r.data[1], int64(len(oldItems)), int64(len(r.items)), oldMap["key\x00"], r.lookup["key\x00"], s.tag, trace, n + 3, -n + 3, oldOK, newOK, s.owner}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	items := make([]string, len(r.items))
	for i, v := range r.items {
		items[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, "|") + "|" + oldLabel + "|" + r.label + "|" + oldMetaText + "|" + r.metaText + "|" + s.label + "|" + strings.Join(items, ",")
}
