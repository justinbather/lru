package lru

type Lru interface {
	Get(key string) (string, bool)
	Put(key string, value string)
	Len() int
}
