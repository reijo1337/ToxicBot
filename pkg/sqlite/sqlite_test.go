package sqlite

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestOpenPreservesSQLiteConnectionDefaults(t *testing.T) {
	t.Parallel()

	db, err := Open(filepath.Join(t.TempDir(), "bot.db"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	var busyTimeout int
	require.NoError(t, db.Get(&busyTimeout, "PRAGMA busy_timeout"))
	require.Equal(t, 5000, busyTimeout)

	var synchronous int
	require.NoError(t, db.Get(&synchronous, "PRAGMA synchronous"))
	require.Equal(t, 1, synchronous, "NORMAL")
}

func TestOpenHonorsExplicitTimeoutAndSynchronousMode(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "bot.db")
	db, err := Open(path + "?_timeout=125&_sync=FULL")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })

	var busyTimeout int
	require.NoError(t, db.Get(&busyTimeout, "PRAGMA busy_timeout"))
	require.Equal(t, 125, busyTimeout)

	var synchronous int
	require.NoError(t, db.Get(&synchronous, "PRAGMA synchronous"))
	require.Equal(t, 2, synchronous, "FULL")
}
