package filebak

import (
	"bytes"
	"errors"
	"io"
	"testing"
)

type errWriter struct{}

func (errWriter) Write(p []byte) (int, error) {
	return 0, errors.New("disk full")
}

func TestCopyPropagates(t *testing.T) {
	err := Backup(errWriter{}, bytes.NewReader([]byte("data")))
	if err == nil {
		t.Fatal("expected error")
	}
	_ = io.EOF
}
