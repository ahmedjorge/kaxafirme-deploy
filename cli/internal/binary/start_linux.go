package binary

import "syscall"

// adoptOrphans makes kxf the parent of the processes the binary leaves behind (child
// subreaper), so they can be stopped with it.
func adoptOrphans() {
	_, _, _ = syscall.RawSyscall(syscall.SYS_PRCTL, 36 /* PR_SET_CHILD_SUBREAPER */, 1, 0)
}
