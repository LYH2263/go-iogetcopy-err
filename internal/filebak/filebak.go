package filebak

import "io"

func Backup(dst io.Writer, src io.Reader) error {
	_, err := io.Copy(dst, src)
	return err
}
