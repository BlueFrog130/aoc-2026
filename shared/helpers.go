package shared

import "iter"

func Map[T, U any](seq iter.Seq[T], transform func(T) U) iter.Seq[U] {
	return func(yield func(U) bool) {
		for v := range seq {
			if !yield(transform(v)) {
				return
			}
		}
	}
}

func Reduce[T, R any](seq iter.Seq[T], initial R, fn func(acc R, v T) R) R {
	acc := initial
	for v := range seq {
		acc = fn(acc, v)
	}
	return acc
}
