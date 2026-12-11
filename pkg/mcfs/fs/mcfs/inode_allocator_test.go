package mcfs

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestInodeAllocatorCollisionHandling(t *testing.T) {
	allocator := newInodeAllocator(func(string) uint64 { return 42 })

	first, err := allocator.inodeForPath("/transfer/first")
	require.NoError(t, err)
	second, err := allocator.inodeForPath("/transfer/second")
	require.NoError(t, err)

	require.Equal(t, uint64(42), first)
	require.NotEqual(t, first, second)
	require.Equal(t, first, mustInodeForPath(t, allocator, "/transfer//first/"))
	require.Equal(t, rootInodeID, mustInodeForPath(t, allocator, "/"))
	require.NotEqual(t, rootInodeID, second)
}

func mustInodeForPath(t *testing.T, allocator *inodeAllocator, path string) uint64 {
	t.Helper()
	inode, err := allocator.inodeForPath(path)
	require.NoError(t, err)
	return inode
}
