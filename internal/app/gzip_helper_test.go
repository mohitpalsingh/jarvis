package app

import (
	"compress/gzip"
	"io"
)

func newGzipReader(r io.Reader) (*gzip.Reader, error) {
	return gzip.NewReader(r)
}
