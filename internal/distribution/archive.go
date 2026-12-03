package distribution

import (
	"archive/tar"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Normalize archive metadata so identical inputs yield identical bytes under
// the same compressor toolchain, independent of mtimes and local ownership.
func writeArchive(ctx context.Context, target, root, prefix string, files []File, evidence map[string][]byte) (err error) {
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer func() {
		if closeErr := out.Close(); err == nil {
			err = closeErr
		}
	}()
	zipped, err := gzip.NewWriterLevel(out, gzip.BestCompression)
	if err != nil {
		return err
	}
	tarred := tar.NewWriter(zipped)
	defer func() {
		if closeErr := tarred.Close(); err == nil {
			err = closeErr
		}
		if closeErr := zipped.Close(); err == nil {
			err = closeErr
		}
	}()
	header := func(name string, size, mode int64) error {
		return tarred.WriteHeader(&tar.Header{Name: prefix + "/" + name, Mode: mode, Size: size, Typeflag: tar.TypeReg, ModTime: time.Unix(0, 0), Format: tar.FormatPAX})
	}
	for _, entry := range files {
		if err = ctx.Err(); err != nil {
			return err
		}
		path := filepath.Join(root, filepath.FromSlash(entry.Path))
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("source file changed type while packaging")
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		err = writeSource(tarred, header, f, info, entry)
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
	}
	names := make([]string, 0, len(evidence))
	for name := range evidence {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		if err = ctx.Err(); err != nil {
			return err
		}
		data := evidence[name]
		if err = header(name, int64(len(data)), 0644); err != nil {
			return err
		}
		if _, err = tarred.Write(data); err != nil {
			return err
		}
	}
	return nil
}
func writeSource(out io.Writer, header func(string, int64, int64) error, f *os.File, before os.FileInfo, entry File) error {
	actual, err := f.Stat()
	if err != nil {
		return err
	}
	if !actual.Mode().IsRegular() || !os.SameFile(before, actual) || actual.Size() != entry.Size {
		return fmt.Errorf("source file changed while packaging")
	}
	if err = header(entry.Path, entry.Size, entry.Mode); err != nil {
		return err
	}
	h := sha256.New()
	if _, err = io.CopyN(io.MultiWriter(out, h), f, entry.Size); err != nil {
		return err
	}
	var extra [1]byte
	if n, err := f.Read(extra[:]); n != 0 || err != io.EOF {
		return fmt.Errorf("source size changed while packaging")
	}
	if hex.EncodeToString(h.Sum(nil)) != entry.SHA256 {
		return fmt.Errorf("source contents changed while packaging")
	}
	return nil
}
