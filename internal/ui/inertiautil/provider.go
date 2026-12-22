package inertiautil

import "net/http"

type Provider[T any] func() T

type HTTP[T any] func(w http.ResponseWriter, r *http.Request) T

type HTTPProvider[T any] = HTTP[Provider[T]]

func Constant[T any](v T) HTTPProvider[T] {
	p := func() T {
		return v
	}
	return func(w http.ResponseWriter, r *http.Request) Provider[T] {
		return p
	}
}
