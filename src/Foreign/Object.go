package Object

import (
	r "gopurs/output/gopurs_runtime"
)

func _CopyST(m r.Value) func(r.Value) r.Value {
	return func(_ r.Value) r.Value {
		return r.ObjectCopy(m)
	}
}

var Empty = r.ObjectTableVal(nil)

func RunST(f func(r.Value) r.Value) r.Value {
	return f(r.Value{})
}

func _FmapObject(m0 r.Value, f func(r.Value) r.Value) r.Value {
	src := r.AsObjectMap(m0)
	dst := make(map[string]r.Value, len(src))
	for k, v := range src {
		dst[k] = f(v)
	}
	return r.ObjectMap(dst)
}

func _MapWithKey(m0 r.Value, f func(string) func(r.Value) r.Value) r.Value {
	src := r.AsObjectMap(m0)
	dst := make(map[string]r.Value, len(src))
	for k, v := range src {
		dst[k] = f(k)(v)
	}
	return r.ObjectMap(dst)
}

func _FoldM(bind func(r.Value) func(func(r.Value) r.Value) r.Value) func(func(r.Value) func(string) func(r.Value) r.Value) func(r.Value) func(r.Value) r.Value {
	return func(f func(r.Value) func(string) func(r.Value) r.Value) func(r.Value) func(r.Value) r.Value {
		return func(mz r.Value) func(r.Value) r.Value {
			return func(mVal r.Value) r.Value {
				m := r.AsObjectMap(mVal)
				acc := mz
				keys := r.ObjectSortedKeys(m)
				for _, k := range keys {
					key := k
					val := m[key]
					acc = bind(acc)(func(z r.Value) r.Value {
						return f(z)(key)(val)
					})
				}
				return acc
			}
		}
	}
}

func _FoldSCObject(mVal r.Value, z r.Value, f func(r.Value) func(string) func(r.Value) r.Value, fromMaybe func(r.Value) func(r.Value) r.Value) r.Value {
	m := r.AsObjectMap(mVal)
	acc := z
	keys := r.ObjectSortedKeys(m)
	sentinel := r.Any(nil)
	for _, k := range keys {
		maybeR := f(acc)(k)(m[k])
		res := fromMaybe(sentinel)(maybeR)
		if res.Type == r.TypeAny && res.UnsafePtr == nil {
			return acc
		}
		acc = res
	}
	return acc
}

func All(f func(string) func(r.Value) bool) func(r.Value) bool {
	return func(mVal r.Value) bool {
		m := r.AsObjectMap(mVal)
		for k, v := range m {
			if !f(k)(v) {
				return false
			}
		}
		return true
	}
}

func Size(m r.Value) int64 {
	return r.ObjectSize(m)
}

func _Lookup(no r.Value, yes func(r.Value) r.Value, k string, m r.Value) r.Value {
	if val, ok := r.ObjectLookup(m, k); ok {
		return yes(val)
	}
	return no
}

func _LookupST(no r.Value, yes func(r.Value) r.Value, k string, m r.Value) func(r.Value) r.Value {
	return func(_ r.Value) r.Value {
		if val, ok := r.ObjectLookup(m, k); ok {
			return yes(val)
		}
		return no
	}
}

func ToArrayWithKey(f func(string) func(r.Value) r.Value) func(r.Value) []r.Value {
	return func(mVal r.Value) []r.Value {
		m := r.AsObjectMap(mVal)
		keys := r.ObjectSortedKeys(m)
		out := make([]r.Value, len(keys))
		for i, k := range keys {
			out[i] = f(k)(m[k])
		}
		return out
	}
}

func Keys(mVal r.Value) []string {
	if mVal.Type == r.TypeObjectTable && mVal.UnsafePtr != nil {
		return r.ObjectTableSortedKeys((*r.ObjectTable)(mVal.UnsafePtr))
	}
	return r.ObjectSortedKeys(r.AsObjectMap(mVal))
}
