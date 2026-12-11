package fsstate

import "sync"

type FSState struct {
	ActivityTracker      *ActivityTracker
	TransferStateTracker *TransferStateTracker
	TransferRequestCache *TransferRequestCache
	cleanupMu            sync.RWMutex
	transferCleanups     []func(string)
}

func NewFSState(tstateTracker *TransferStateTracker, trCache *TransferRequestCache, activityTracker *ActivityTracker) *FSState {
	return &FSState{
		TransferStateTracker: tstateTracker,
		TransferRequestCache: trCache,
		ActivityTracker:      activityTracker,
	}
}

func (s *FSState) GetCache() *TransferRequestCache {
	return s.TransferRequestCache
}

// RegisterTransferRequestCleanup adds a handler called when transfer request state is removed.
func (s *FSState) RegisterTransferRequestCleanup(cleanup func(string)) {
	if cleanup == nil {
		return
	}

	s.cleanupMu.Lock()
	s.transferCleanups = append(s.transferCleanups, cleanup)
	s.cleanupMu.Unlock()
}

func (s *FSState) RemoveTransferRequestState(uuid string) {
	s.ActivityTracker.RemoveActivityFromTracking(uuid)
	s.TransferStateTracker.DeleteBase(uuid)
	s.TransferRequestCache.RemoveTransferRequestByUUID(uuid)

	s.cleanupMu.RLock()
	cleanups := append([]func(string){}, s.transferCleanups...)
	s.cleanupMu.RUnlock()

	for _, cleanup := range cleanups {
		cleanup(uuid)
	}
}
