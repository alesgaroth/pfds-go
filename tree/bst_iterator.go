package tree

import (
	"fmt"

	"github.com/alesgaroth/pfds-go/interfaces"
	"github.com/alesgaroth/pfds-go/list"
)

type AbsTree[T any] interface {
	Left() AbsTree[T]
	Right() AbsTree[T]
	Data() T
	IsEmpty() bool
}

type BsSeq[T any] struct {
	stack interfaces.Stack[AbsTree[T]]
}

func (t *Tree[T]) Left() AbsTree[T] {
	return t.left
}
func (t *Tree[T]) Right() AbsTree[T] {
	return t.right
}
func (t *Tree[T]) Data() T {
	return t.data
}

func (t *Tree[T]) Sequence() interfaces.Stack[T] {
	return Sequence(t)
}
func Sequence[T any](t AbsTree[T]) interfaces.Stack[T] {
	if t == nil || t.IsEmpty() {
		return nil //list.EmptyList[T]()
	}
	var stack interfaces.Stack[AbsTree[T]] = list.EmptyList[AbsTree[T]]()
	for ; t != nil; t = t.Left() {
		stack = stack.Cons(t)
	}
	return &BsSeq[T]{stack}
}

func (seq *BsSeq[T]) IsEmpty() bool {
	return seq.stack.IsEmpty()
}
func (seq *BsSeq[T]) Head() T {
	if seq.IsEmpty() {
		var t T
		return t
	}
	t := seq.stack.Head()
	return t.Data() // panic if we somehow got a nil
}
func (seq *BsSeq[T]) Tail() interfaces.Stack[T] {
	if seq.IsEmpty() {
		return nil //list.EmptyList[T]()
	}
	t := seq.stack.Head()
	stack := seq.stack.Tail()
	for t = t.Right(); t != nil; t = t.Left() {
		stack = stack.Cons(t)
	}
	return &BsSeq[T]{stack}
}

/*func (t *Tree[T]) Count() int {
	if t == nil {
		return 0
	}
	return t.Left().Count() + 1 + t.Right().Count()
} */

func CountExplicitStack[T Ordered[T]](t AbsTree[T]) int {
	if t == nil {
		return 0
	}
	var stack interfaces.Stack[AbsTree[T]] = list.EmptyList[AbsTree[T]]()
	for ; t != nil; t = t.Left() {
		stack = stack.Cons(t)
	}

	//  main loop
	count := 0
	for !stack.IsEmpty() {
		t = stack.Head()
		count += 1
		stack = stack.Tail()
		t = t.Right()
		for ; t != nil; t = t.Left() {
			stack = stack.Cons(t)
		}
	}

	return count
}

func (t *BsSeq[T]) GetEmpty() interfaces.Stack[T] {
	return nil
}
func (t *BsSeq[T]) Cons(value T) interfaces.Stack[T] {
	return list.Prepend[T](value, t)
}

func (t *BsSeq[T]) String() string {
	return fmt.Sprintf("[-]%v", t.stack)
}
