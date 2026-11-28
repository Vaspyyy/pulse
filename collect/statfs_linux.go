package collect

import "syscall"

// tmpfsMagic is TMPFS_MAGIC from linux/magic.h.
const tmpfsMagic = 0x01021994

func statfs(p string) (Fill, bool) {
	var st syscall.Statfs_t
	if syscall.Statfs(p, &st) != nil {
		return Fill{}, false
	}
	bs := uint64(st.Bsize)
	return Fill{Total: st.Blocks * bs, Free: st.Bavail * bs, TmpFS: st.Type == tmpfsMagic}, true
}
