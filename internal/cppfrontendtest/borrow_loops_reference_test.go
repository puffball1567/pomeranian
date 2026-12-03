package cppfrontendtest

import (
	"strconv"
	"strings"
)

func handwrittenBorrowLoop(seed int64) string {
	n := seed % 1000
	count := seed % 6
	if count < 0 {
		count = -count
	}
	r := projectionReferenceFresh(n)
	start, limit := r.tag, r.tag+count
	var whileSum, trace int64
	for {
		trace++
		if r.tag >= limit {
			break
		}
		i := r.tag - start
		local := projectionReferenceFresh(i)
		view := &local.owner
		if i%2 == 0 {
			view = &r.owner
		}
		whileSum += *view
		r.owner += 2
		r.second++
		r.tag++
		if i == 1 {
			continue
		}
		whileSum += local.tag
		if i == 3 {
			break
		}
	}
	values := []int64{whileSum, trace, r.owner, r.second, r.tag}
	var forSum int64
	for i := int64(0); i < count; i++ {
		local := i + 3
		view := &local
		forSum += *view
		if i == 1 {
			continue
		}
		forSum += local
		r.second += i
		if i == 3 {
			break
		}
	}
	values = append(values, forSum, r.second)
	var doSum, i int64
	for {
		local := i
		view := &local
		doSum += *view
		r.tag++
		i++
		if i != 2 {
			r.second++
		}
		if i >= count {
			break
		}
	}
	values = append(values, doSum, r.tag, r.second)
	var nested int64
	for i := int64(0); i < 3; i++ {
		local := projectionReferenceFresh(i)
		for j := 0; j < 2; j++ {
			view := &local.owner
			nested += *view
		}
		local.owner = i + 10
		nested += local.owner
	}
	nested += r.owner
	early := r.tag
	if seed%2 == 0 {
		early = 1
	}
	var observed int64
	if seed%2 == 0 {
		view := &r.owner
		for i := int64(0); i < count; i++ {
			observed += *view
		}
	}
	r.owner = n + 90
	values = append(values, nested, early, observed, r.owner, r.tag, 2*n+1, -2*n+1, r.data[0], r.second, 0, n+1)
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = strconv.FormatInt(v, 10)
	}
	items := make([]string, len(r.items))
	for i, v := range r.items {
		items[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, "|") + "|" + r.label + "|" + r.metaText + "|" + strings.Join(items, ",")
}
