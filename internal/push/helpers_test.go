package push

import (
	"crypto/rand"
	"io"
	"net/http"
)

func nil2() io.Reader { return rand.Reader }

func readAll(r *http.Request) []byte {
	b, _ := io.ReadAll(r.Body)
	return b
}
