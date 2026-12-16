//go:build darwin

package disk

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func Allocate(f *os.File, offset int64, size int64) error {
	if offset <= 0 {
		return fmt.Errorf("invalid volume offset: %d", offset)
	}

	if size <= 0 {
		return fmt.Errorf("invalid allocation size: %d", size)
	}

	store := unix.Fstore_t{
		Flags:   unix.F_ALLOCATEALL,
		Posmode: unix.F_VOLPOSMODE,
		Offset:  offset,
		Length:  size,
	}

	err := unix.FcntlFstore(
		f.Fd(),
		unix.F_PREALLOCATE,
		&store,
	)

	if err != nil {
		return fmt.Errorf(
			"macOS preallocation failed: offset=%d size=%d: %w",
			offset,
			size,
			err,
		)
	}

	return nil
}
