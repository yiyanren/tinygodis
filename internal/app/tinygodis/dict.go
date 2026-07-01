//go:build linux

package tinygodis

import "time"

type Dict struct {
	data   map[string]any
	expire map[string]int64
}

func NewDict() *Dict {
	return &Dict{
		data:   make(map[string]any, 64),
		expire: make(map[string]int64, 64),
	}
}

func (dict *Dict) Get(key string) (any, int64) {
	data, ok := dict.data[key]
	if !ok {
		return nil, KeyNotExist
	}

	ts, ok := dict.expire[key]
	if !ok {
		return data, KeepTTL
	}

	now := time.Now().UnixNano()
	if ts < now {
		dict.delete(key)
		return nil, KeyNotExist
	}

	return data, (ts - now) / int64(time.Second)
}

func (dict *Dict) Set(key string, data any) {
	dict.data[key] = data
}

func (dict *Dict) SetWithTTL(key string, data any, ttl int64) {
	if ttl > 0 {
		dict.expire[key] = ttl
	}
	dict.data[key] = data
}

func (dict *Dict) delete(key string) {
	delete(dict.data, key)
	delete(dict.expire, key)
}

func (dict *Dict) Delete(key string) bool {
	_, ok := dict.data[key]
	if !ok {
		return false
	}
	dict.delete(key)
	return true
}

func (dict *Dict) SetTTL(key string, ttl int64) int {
	_, ok := dict.data[key]
	if !ok {
		return 0
	}

	ts, ok := dict.expire[key]
	if ok && ts < time.Now().UnixNano() {
		dict.delete(key)
		return 0
	}

	dict.expire[key] = ttl
	return 1
}

func (dict *Dict) EvictExpired() {
	var count int
	now := time.Now().UnixNano()
	for key, ts := range dict.expire {
		if now > ts {
			dict.Delete(key)
		}
		count++
		if count > 20 {
			return
		}
	}
}
