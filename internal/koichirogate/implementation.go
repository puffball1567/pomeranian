package koichirogate

import (
	"io"
	"os"
)

// WriteImplementation stages C++ with all mandatory analysis axes enabled.
func WriteImplementation(path string, data []byte) (err error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	defer func() {
		if e := f.Close(); err == nil {
			err = e
		}
	}()
	if _, err = io.WriteString(f, ImplementationOptIns); err != nil {
		return err
	}
	_, err = f.Write(data)
	return err
}
