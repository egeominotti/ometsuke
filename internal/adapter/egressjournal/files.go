package egressjournal

import (
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"
)

// Open a directory descriptor before validating it. All subsequent writes
// and acknowledgements are relative to that same verified descriptor.
func (j *Journal) privateDir(parent, name string, persistent, create bool) (*os.File, error) {
	const flags = unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC | unix.O_NOFOLLOW
	parentFD, err := unix.Open(parent, flags, 0)
	if err != nil {
		return nil, err
	}
	defer unix.Close(parentFD)
	if persistent {
		if err := checkPrivate(parentFD, j.uid, unix.S_IFDIR, 0700); err != nil {
			return nil, err
		}
	}
	if create {
		err := unix.Mkdirat(parentFD, name, 0700)
		if err != nil && !errors.Is(err, unix.EEXIST) {
			return nil, err
		}
		if err := unix.Fsync(parentFD); err != nil {
			return nil, err
		}
	}
	fd, err := unix.Openat(parentFD, name, flags, 0)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(uintptr(fd), filepath.Join(parent, name))
	if err := checkPrivate(fd, j.uid, unix.S_IFDIR, 0700); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

func checkPrivate(fd int, uid, kind, mode uint32) error {
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return err
	}
	m := uint32(st.Mode)
	if st.Uid != uid || m&unix.S_IFMT != kind || m&07777 != mode {
		return errors.New("recovery journal has unsafe ownership, type or permissions")
	}
	return nil
}

func publish(dir *os.File, name string, data []byte) error {
	dfd := int(dir.Fd())
	tmp := ".pending-" + rand.Text()
	fd, err := unix.Openat(dfd, tmp, unix.O_WRONLY|unix.O_CREAT|unix.O_EXCL|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0600)
	if err != nil {
		return err
	}
	defer unix.Unlinkat(dfd, tmp, 0)
	f := os.NewFile(uintptr(fd), tmp)
	if _, err := f.Write(data); err != nil {
		return errors.Join(err, f.Close())
	}
	if err := errors.Join(f.Sync(), f.Close()); err != nil {
		return err
	}
	// A result may never overwrite an already published result.
	if err := unix.Linkat(dfd, tmp, dfd, name, 0); err != nil {
		return fmt.Errorf("publish recovery receipt: %w", err)
	}
	return errors.Join(unix.Unlinkat(dfd, tmp, 0), dir.Sync())
}
