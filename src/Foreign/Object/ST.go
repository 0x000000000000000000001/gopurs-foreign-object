package Data_Foreign_Object_ST

import "gopurs/output/gopurs_runtime"

func NewImpl(_ gopurs_runtime.Value) gopurs_runtime.Value {
	return gopurs_runtime.ObjectMap(make(map[string]gopurs_runtime.Value))
}

func PeekImpl(just func(gopurs_runtime.Value) gopurs_runtime.Value, nothing gopurs_runtime.Value, k string, m gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	if val, ok := gopurs_runtime.ObjectLookup(m, k); ok {
		return just(val)
	}
	return nothing
}

func Poke(k string, v gopurs_runtime.Value, m gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	mp := gopurs_runtime.AsObjectMap(m)
	mp[k] = v
	return m
}

func DeleteImpl(k string, m gopurs_runtime.Value, _ gopurs_runtime.Value) gopurs_runtime.Value {
	mp := gopurs_runtime.AsObjectMap(m)
	delete(mp, k)
	return m
}
