package pdfgen

import (
	"os"
)

type FileReadCloser struct {
	path    string
	tempDir string
	file    *os.File
}

func (f *FileReadCloser) Read(p []byte) (n int, err error) {
	if f.file == nil {
		var err error
		f.file, err = os.Open(f.path)
		if err != nil {
			return 0, err
		}
	}
	return f.file.Read(p)
}

func (f *FileReadCloser) Close() error {
	if f.file != nil {
		f.file.Close()
	}
	return os.RemoveAll(f.tempDir)
}
