package maybe

import (
	"math/rand"
	"reflect"
	"testing"
	"testing/quick"
)

var _ Maybe[int] = None[int]()
var _ Maybe[int] = Some(42)

func TestMaybeSomething(t *testing.T) {
	property := func(m Maybe[int]) bool {
		_, ok := m.Get()
		return ok
	}
	if err := quick.Check(func(i int) bool {
		return property(Some(i))
	}, nil); err != nil {
		t.Error(err)
	}
}

func TestMaybeNothing(t *testing.T) {
	property := func(m Maybe[int]) bool {
		_, ok := m.Get()
		return !ok
	}
	if err := quick.Check(func() bool {
		return property(None[int]())
	}, nil); err != nil {
		t.Error(err)
	}
}

func TestMaybeMap(t *testing.T) {
	property := func(m Maybe[int]) bool {
		_, ok := m.Get()
		pred := func(i int) bool {
			return ok
		}
		bok, _ := Map(m, pred).Get()
		return bok == ok
	}
	if err := quick.Check(property, nil); err != nil {
		t.Error(err)
	}
}

func (Maybe[T]) Generate(r *rand.Rand, size int) reflect.Value {
	if r.NormFloat64() >= 0.5 {
		return reflect.ValueOf(None[int]())
	} else {
		return reflect.ValueOf(Some(r.Intn(size)))
	}
}
