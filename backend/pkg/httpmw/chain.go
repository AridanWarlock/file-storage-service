package httpmw

import "net/http"

type Chain []func(http.Handler) http.Handler

func (c Chain) Then(next http.Handler) http.Handler {
	for i := len(c) - 1; i >= 0; i-- {
		next = c[i](next)
	}
	return next
}
