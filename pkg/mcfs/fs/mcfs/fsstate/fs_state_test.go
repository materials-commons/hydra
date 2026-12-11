package fsstate

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestRemoveTransferRequestStateRunsCleanup(t *testing.T) {
	state := NewFSState(NewTransferStateTracker(), &TransferRequestCache{}, NewActivityTracker())
	var cleanedTransfer string
	state.RegisterTransferRequestCleanup(func(uuid string) {
		cleanedTransfer = uuid
	})

	state.RemoveTransferRequestState("closed-transfer")

	require.Equal(t, "closed-transfer", cleanedTransfer)
}
