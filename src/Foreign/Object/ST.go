package Data_Foreign_Object_ST

import r "gopurs/output/gopurs_runtime"

func NewImpl(_ r.Value) r.Value {
	return r.ObjectMap(make(map[string]r.Value))
}

func PeekImpl(just func(r.Value) r.Value, nothing r.Value, k string, m r.Value, _ r.Value) r.Value {
	if val, ok := r.ObjectLookup(m, k); ok {
		return just(val)
	}
	return nothing
}

func Poke(k string, v r.Value, m r.Value, _ r.Value) r.Value {
	mp := r.AsObjectMap(m)
	mp[k] = v
	return m
}

func DeleteImpl(k string, m r.Value, _ r.Value) r.Value {
	mp := r.AsObjectMap(m)
	delete(mp, k)
	return m
}
