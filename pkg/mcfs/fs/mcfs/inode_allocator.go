package mcfs

import (
	"errors"
	"hash/fnv"
	"path"
	"strings"
	"sync"
)

const rootInodeID uint64 = 1

var errInodeSpaceExhausted = errors.New("inode space exhausted")

type inodeAllocator struct {
	mu          sync.Mutex
	pathToInode map[string]uint64
	inodeToPath map[uint64]string
	hashPath    func(string) uint64
}

func newInodeAllocator(hashPath func(string) uint64) *inodeAllocator {
	if hashPath == nil {
		hashPath = hashInodePath
	}

	return &inodeAllocator{
		pathToInode: make(map[string]uint64),
		inodeToPath: make(map[uint64]string),
		hashPath:    hashPath,
	}
}

// inodeForPath creates a unique uint64 inode ID for a given path. It hashes the path
// and then ensures it's unique by looking it up in a hashmap. If the id isn't unique
// then it is incremented until a unique id is found.
func (a *inodeAllocator) inodeForPath(fullPath string) (uint64, error) {
	canonicalPath := canonicalInodePath(fullPath)
	if canonicalPath == "/" {
		return rootInodeID, nil
	}

	a.mu.Lock()
	defer a.mu.Unlock()

	if inode, ok := a.pathToInode[canonicalPath]; ok {
		return inode, nil
	}

	candidate := a.hashPath(canonicalPath)
	if candidate < 2 {
		candidate = 2
	}
	firstCandidate := candidate

	for {
		if existingPath, ok := a.inodeToPath[candidate]; !ok {
			a.pathToInode[canonicalPath] = candidate
			a.inodeToPath[candidate] = canonicalPath
			return candidate, nil
		} else if existingPath == canonicalPath {
			return candidate, nil
		}

		candidate++
		if candidate < 2 {
			candidate = 2
		}
		if candidate == firstCandidate {
			return 0, errInodeSpaceExhausted
		}
	}
}

func (a *inodeAllocator) removeTransfer(transferUUID string) {
	transferPath := canonicalInodePath("/" + transferUUID)
	if transferPath == "/" {
		return
	}
	transferPathPrefix := transferPath + "/"

	a.mu.Lock()
	defer a.mu.Unlock()

	for fullPath, inode := range a.pathToInode {
		if fullPath == transferPath || strings.HasPrefix(fullPath, transferPathPrefix) {
			delete(a.pathToInode, fullPath)
			if a.inodeToPath[inode] == fullPath {
				delete(a.inodeToPath, inode)
			}
		}
	}
}

func canonicalInodePath(fullPath string) string {
	if !strings.HasPrefix(fullPath, "/") {
		fullPath = "/" + fullPath
	}
	return path.Clean(fullPath)
}

func hashInodePath(fullPath string) uint64 {
	h := fnv.New64a()
	_, _ = h.Write([]byte(fullPath))
	return h.Sum64()
}
