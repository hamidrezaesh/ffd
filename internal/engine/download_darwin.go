//go:build darwin

package engine

import (
	"fmt"
	"os"

	"github.com/hamidrezaesh/ffd/internal/disk"
	"github.com/hamidrezaesh/ffd/internal/scheduler"
)

type download struct {
	file *os.File
}

func newDownload(fileInfo disk.FileInfo) (*download, error) {
	file, err := disk.Create(fileInfo)
	if err != nil {
		return nil, err
	}

	// Preallocate the entire file once.
	if err := disk.Allocate(file, 0, fileInfo.TotalSize); err != nil {
		file.Close()
		return nil, err
	}

	return &download{
		file: file,
	}, nil
}

func (d *download) Write(chunk scheduler.Chunk) error {
	_, err := d.file.WriteAt(
		chunk.Bytes,
		chunk.Offset,
	)
	if err != nil {
		return fmt.Errorf("write chunk: %w", err)
	}

	return nil
}

func (d *download) Close() error {
	return d.file.Close()
}
