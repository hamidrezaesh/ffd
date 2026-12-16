//go:build darwin

package disk

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func Allocate(f *os.File, offset int64, size int64) error {
	if offset != 0 {
		return fmt.Errorf("macOS preallocation requires offset 0, got %d", offset)
	}

	if size <= 0 {
		return fmt.Errorf("invalid allocation size: %d", size)
	}

	store := unix.Fstore_t{
		Flags:      unix.F_ALLOCATEALL,
		Posmode:    unix.F_PEOFPOSMODE,
		Offset:     0,
		Length:     size,
		Bytesalloc: 0,
	}

	err := unix.FcntlFstore(
		f.Fd(),
		unix.F_PREALLOCATE,
		&store,
	)

	if err != nil {
		return fmt.Errorf(
			"macOS preallocation failed: size=%d: %w",
			size,
			err,
		)
	}

	return nil
}
