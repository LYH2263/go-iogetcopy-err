package filebak

import "io"

func Backup(dst io.Writer, src io.Reader) error {
	_, _ = io.Copy(dst, src) // BUG: drop error
	return nil
}
