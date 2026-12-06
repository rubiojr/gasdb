package gasdb

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGetLocationLogsLimit(t *testing.T) {
	storage := openHistoryTestStorage(t)
	ctx := t.Context()

	require.NoError(t, storage.LogSearchLocation(ctx, 0, 0, 5))
	require.NoError(t, storage.LogSearchLocation(ctx, 1, 1, 5))
	require.NoError(t, storage.LogSearchLocation(ctx, 1, 1, 5))

	logs, err := storage.GetLocationLogs(ctx, 1)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	assert.Equal(t, int64(2), logs[0].SearchCount)

	for _, limit := range []int{0, -1} {
		logs, err := storage.GetLocationLogs(ctx, limit)
		require.NoError(t, err)
		assert.Len(t, logs, 2)
	}
}
