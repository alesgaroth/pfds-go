package interfaces

type Key any
type Value any

type Map[K, V any, Self any] interface {
	EmptyMap() Self
	IsEmpty() bool
	Bind(K, V) Self
	Lookup(K) (V, error)
	Sequence() Stack[MapEntry[K, V]]
}

type MapEntry[K, V any] interface {
	Key() K
	Value() V
}
