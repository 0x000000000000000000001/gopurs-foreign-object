package Object

import (
	"gopurs/output/gopurs_runtime"
)

func _CopyST(m gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
	return func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		return gopurs_runtime.ObjectCopy(m)
	}
}

var Empty = gopurs_runtime.ObjectTableVal(nil)

func RunST(f func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
	return f(gopurs_runtime.Value{})
}

func _FmapObject(m0 gopurs_runtime.Value, f func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
	src := gopurs_runtime.AsObjectMap(m0)
	dst := make(map[string]gopurs_runtime.Value, len(src))
	for k, v := range src {
		dst[k] = f(v)
	}
	return gopurs_runtime.ObjectMap(dst)
}

func _MapWithKey(m0 gopurs_runtime.Value, f func(string) func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
	src := gopurs_runtime.AsObjectMap(m0)
	dst := make(map[string]gopurs_runtime.Value, len(src))
	for k, v := range src {
		dst[k] = f(k)(v)
	}
	return gopurs_runtime.ObjectMap(dst)
}

func _FoldM(bind func(gopurs_runtime.Value) func(func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value) func(func(gopurs_runtime.Value) func(string) func(gopurs_runtime.Value) gopurs_runtime.Value) func(gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
	return func(f func(gopurs_runtime.Value) func(string) func(gopurs_runtime.Value) gopurs_runtime.Value) func(gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
		return func(mz gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
			return func(mVal gopurs_runtime.Value) gopurs_runtime.Value {
				m := gopurs_runtime.AsObjectMap(mVal)
				acc := mz
				keys := gopurs_runtime.ObjectSortedKeys(m)
				for _, k := range keys {
					key := k
					val := m[key]
					acc = bind(acc)(func(z gopurs_runtime.Value) gopurs_runtime.Value {
						return f(z)(key)(val)
					})
				}
				return acc
			}
		}
	}
}

func _FoldSCObject(mVal gopurs_runtime.Value, z gopurs_runtime.Value, f func(gopurs_runtime.Value) func(string) func(gopurs_runtime.Value) gopurs_runtime.Value, fromMaybe func(gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value) gopurs_runtime.Value {
	m := gopurs_runtime.AsObjectMap(mVal)
	acc := z
	keys := gopurs_runtime.ObjectSortedKeys(m)
	sentinel := gopurs_runtime.Any(nil)
	for _, k := range keys {
		maybeR := f(acc)(k)(m[k])
		res := fromMaybe(sentinel)(maybeR)
		if res.Type == gopurs_runtime.TypeAny && res.UnsafePtr == nil {
			return acc
		}
		acc = res
	}
	return acc
}

func All(f func(string) func(gopurs_runtime.Value) bool) func(gopurs_runtime.Value) bool {
	return func(mVal gopurs_runtime.Value) bool {
		m := gopurs_runtime.AsObjectMap(mVal)
		for k, v := range m {
			if !f(k)(v) {
				return false
			}
		}
		return true
	}
}

func Size(m gopurs_runtime.Value) int64 {
	return gopurs_runtime.ObjectSize(m)
}

func _Lookup(no gopurs_runtime.Value, yes func(gopurs_runtime.Value) gopurs_runtime.Value, k string, m gopurs_runtime.Value) gopurs_runtime.Value {
	if val, ok := gopurs_runtime.ObjectLookup(m, k); ok {
		return yes(val)
	}
	return no
}

func _LookupST(no gopurs_runtime.Value, yes func(gopurs_runtime.Value) gopurs_runtime.Value, k string, m gopurs_runtime.Value) func(gopurs_runtime.Value) gopurs_runtime.Value {
	return func(_ gopurs_runtime.Value) gopurs_runtime.Value {
		if val, ok := gopurs_runtime.ObjectLookup(m, k); ok {
			return yes(val)
		}
		return no
	}
}

func ToArrayWithKey(f func(string) func(gopurs_runtime.Value) gopurs_runtime.Value) func(gopurs_runtime.Value) []gopurs_runtime.Value {
	return func(mVal gopurs_runtime.Value) []gopurs_runtime.Value {
		m := gopurs_runtime.AsObjectMap(mVal)
		keys := gopurs_runtime.ObjectSortedKeys(m)
		out := make([]gopurs_runtime.Value, len(keys))
		for i, k := range keys {
			out[i] = f(k)(m[k])
		}
		return out
	}
}

func Keys(mVal gopurs_runtime.Value) []string {
	if mVal.Type == gopurs_runtime.TypeObjectTable && mVal.UnsafePtr != nil {
		return gopurs_runtime.ObjectTableSortedKeys((*gopurs_runtime.ObjectTable)(mVal.UnsafePtr))
	}
	return gopurs_runtime.ObjectSortedKeys(gopurs_runtime.AsObjectMap(mVal))
}
