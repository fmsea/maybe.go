package maybe

import ()

type Maybe[T any] struct {
	val T
	ok  bool
}

func Some[T any](v T) Maybe[T] {
	return Maybe[T]{v, true}
}

func None[T any]() Maybe[T] {
	return Maybe[T]{}
}

func (m Maybe[T]) Get() (T, bool) {
	return m.val, m.ok
}

func Map[T any, U any](m Maybe[T], fn func(T) U) Maybe[U] {
	t, ok := m.Get()
	if !ok {
		return None[U]()
	} else {
		return Some(fn(t))
	}
}
