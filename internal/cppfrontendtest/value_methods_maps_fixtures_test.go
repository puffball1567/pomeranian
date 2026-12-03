package cppfrontendtest

import (
	"fmt"
	"strings"
)

func valueMapMethodSource(profiles []mapSnapshotProfile) string {
	var source strings.Builder
	for _, p := range profiles {
		fmt.Fprintf(&source, `function MethodMap%d(seed:uint64,n:uint32):{original:Map<%s,%s>,updated:Map<%s,%s>,deleted:Map<%s,%s>,merged:Map<%s,%s>,walked:Map<%s,%s>,indexed:Map<%s,%s>,keys:Array<%s>,values:Array<%s>,entries:Array<{key:%s,value:%s}>,read:{ok:boolean,value:%s},has:boolean}{let table=new Map<%s,%s>();`, p.id, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.key.name, p.value.name, p.value.name, p.key.name, p.value.name)
		for i := 0; i < 5; i++ {
			fmt.Fprintf(&source, `if(n>%d){table=table.set(%s,%s);}`, i, p.key.items[i], p.value.items[i])
		}
		fmt.Fprintf(&source, `const keys=table.keys();const values=table.values();const entries=table.entries();const read=table.get(%s);const missing=true;const has=table.has(%s);
const updated=table.set(%s,%s);const deleted=updated.delete(%s);const rhs=new Map<%s,%s>().set(%s,%s).set(%s,%s);const merged=table.merge(rhs);
let walked=new Map<%s,%s>();for(const {key,value} of table.entries()){walked=walked.set(key,value);}
let indexed=new Map<%s,%s>();for(const [index,entry] of entries.entries()){indexed=indexed.set(entry.key,entry.value);}
return {original:table,updated,deleted,merged,walked,indexed,keys,values,entries,read,has};}
`, p.key.items[0], p.key.needle, p.key.items[0], p.value.items[4], p.key.items[1], p.key.name, p.value.name, p.key.items[0], p.value.items[3], p.key.items[2], p.value.items[4], p.key.name, p.value.name, p.key.name, p.value.name)
	}
	source.WriteString(`function result():int64{return 0;}`)
	return source.String()
}

type valueMapMethodReference struct {
	maps         []map[any]collectionValue
	keys, values []collectionValue
	read         collectionValue
	ok, has      bool
}

func valueMapMethodExpected(p mapSnapshotProfile, row mapSnapshotInput) valueMapMethodReference {
	keys, values := p.key.values(row.seed), p.value.values(row.seed)
	table := map[any]collectionValue{}
	for i := uint32(0); i < row.n; i++ {
		table[keys[i].value] = values[i]
	}
	clone := func(input map[any]collectionValue) map[any]collectionValue {
		r := map[any]collectionValue{}
		for k, v := range input {
			r[k] = v
		}
		return r
	}
	updated := clone(table)
	updated[keys[0].value] = values[4]
	deleted := clone(updated)
	delete(deleted, keys[1].value)
	rhs := map[any]collectionValue{}
	rhs[keys[0].value] = values[3]
	rhs[keys[2].value] = values[4]
	merged := clone(table)
	for k, v := range rhs {
		merged[k] = v
	}
	r := valueMapMethodReference{maps: []map[any]collectionValue{table, updated, deleted, merged, clone(table), clone(table)}, read: extractZero(p.value)}
	for k, v := range table {
		r.keys = append(r.keys, collectionToken(k))
		r.values = append(r.values, v)
	}
	if v, ok := table[keys[0].value]; ok {
		r.ok = true
		r.read = v
	}
	_, r.has = table[p.key.find(row.seed, true).value]
	return r
}
