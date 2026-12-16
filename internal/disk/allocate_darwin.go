//go:build darwin

package disk

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

func Allocate(f *os.File, offset int64, size int64) error {
	if offset < 0 {
		return fmt.Errorf("invalid allocation offset: %d", offset)
	}

	if size <= 0 {
		return fmt.Errorf("invalid allocation size: %d", size)
	}

	posmode := int32(unix.F_VOLPOSMODE)

	if offset == 0 {
		posmode = unix.F_PEOFPOSMODE
	}

	store := unix.Fstore_t{
		Flags:      unix.F_ALLOCATEALL,
		Posmode:    posmode,
		Offset:     offset,
		Length:     size,
		Bytesalloc: 0,
	}

	fmt.Printf(
		"F_PREALLOCATE input: flags=%d posmode=%d offset=%d length=%d\n",
		store.Flags,
		store.Posmode,
		store.Offset,
		store.Length,
	)

	err := unix.FcntlFstore(
		f.Fd(),
		unix.F_PREALLOCATE,
		&store,
	)

	fmt.Printf(
		"F_PREALLOCATE output: bytesalloc=%d\n",
		store.Bytesalloc,
	)

	if err != nil {
		return fmt.Errorf(
			"macOS preallocation failed: flags=%d posmode=%d offset=%d size=%d bytesalloc=%d: %w",
			store.Flags,
			store.Posmode,
			store.Offset,
			store.Length,
			store.Bytesalloc,
			err,
		)
	}

	return nil
}
