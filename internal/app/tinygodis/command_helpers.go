//go:build linux

package tinygodis

import (
	"github.com/yiyanren/tinygodis/internal/bytesconv"
	"github.com/yiyanren/tinygodis/internal/hash"
	"github.com/yiyanren/tinygodis/internal/list"
	"github.com/yiyanren/tinygodis/internal/zset"
)

func fetchMap(key []byte, setnx ...bool) (Map, error) {
	return fetch(key, func() Map { return hash.New() }, setnx...)
}

func fetchList(key []byte, setnx ...bool) (List, error) {
	return fetch(key, func() List { return list.New() }, setnx...)
}

func fetchSet(key []byte, setnx ...bool) (Set, error) {
	return fetch(key, func() Set { return hash.NewZipSet() }, setnx...)
}

func fetchZSet(key []byte, setnx ...bool) (ZSet, error) {
	return fetch(key, func() ZSet { return zset.NewZipZSet() }, setnx...)
}

func fetch[T any](key []byte, new func() T, setnx ...bool) (T, error) {
	object, ttl := db.dict.Get(bytesconv.B2S(key))
	if ttl != KeyNotExist {
		v, ok := object.(T)
		if !ok {
			return v, errWrongType
		}
		if len(setnx) > 0 && setnx[0] {
			switch data := object.(type) {
			case *hash.ZipSet:
				if data.Len() >= 512 {
					object = data.ToSet()
					db.dict.Set(string(key), object)
					return object.(T), nil
				}
			case *zset.ZipZSet:
				if data.Len() >= 256 {
					object = data.ToZSet()
					db.dict.Set(string(key), object)
					return object.(T), nil
				}
			}
		}
		return v, nil
	}

	v := new()
	if len(setnx) > 0 && setnx[0] {
		db.dict.Set(string(key), v)
	}

	return v, nil
}

func getObjectType(object any) ObjectType {
	switch object.(type) {
	case []byte:
		return TypeString
	case int:
		return TypeInteger
	case *hash.ZipMap:
		return TypeMap
	case *hash.Set:
		return TypeSet
	case *hash.ZipSet:
		return TypeZipSet
	case *list.QuickList:
		return TypeList
	case *zset.ZSet:
		return TypeZSet
	case *zset.ZipZSet:
		return TypeZipZSet
	}
	return TypeUnknown
}
