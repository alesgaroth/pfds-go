package list

import (
	"fmt"

	"github.com/alesgaroth/pfds-go/interfaces"
)

type List[T any] struct {
	data T
	next interfaces.Stack[T]
}

func EmptyList[T any]() *List[T] {
	return nil
}

func (l *List[T]) GetEmpty() interfaces.Stack[T] {
	return nil
}

func (l *List[T]) IsEmpty() bool {
	return l == nil
}
func (l *List[T]) Cons(t T) interfaces.Stack[T] {
	return &List[T]{t, l}
}
func (l *List[T]) Head() T {
	if l == nil {
		var zero T
		return zero
	} else {
		return l.data
	}
}
func (l *List[T]) Tail() interfaces.Stack[T] {
	if l == nil {
		return (*List[T])(nil)
	} else {
		return l.next
	}
}
func Prepend[T any](t T, s interfaces.Stack[T]) interfaces.Stack[T] {
	return &List[T]{t, s}
}

func Length[T any](s interfaces.Stack[T]) int {
	var k = 0
	for k = 0; s != nil && !s.IsEmpty(); k += 1 {
		s = s.Tail()
	}
	return k
}
func (l *List[T])String() string {
	return fmt.Sprintf(" {%v:%v}", l.data, l.next)
}
