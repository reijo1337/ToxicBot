package db

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/reijo1337/ToxicBot/internal/features/message"
	"github.com/reijo1337/ToxicBot/internal/features/stats"
	"github.com/reijo1337/ToxicBot/pkg/sqlite"
	"github.com/stretchr/testify/require"
)

func TestResponseLogStorage_ReadsExistingAndNewTimestamps(t *testing.T) {
	t.Parallel()

	path := filepath.Join(t.TempDir(), "bot.db")
	migrateFile(t, path)
	conn, err := sqlite.Open(path)
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })

	ctx := context.Background()
	const insertLegacy = `insert into response_log ("date", "type", chat_id_hash, user_id_hash, extra)
values ('2026-10-30 12:00:00.123456789+03:00', 'on_text', X'01', X'02', '{"text_generation_type":"ai"}')`
	_, err = conn.ExecContext(ctx, insertLegacy)
	require.NoError(t, err)

	store := NewResponseLogStorage(NewConnGetter(conn))
	legacyDate := time.Date(2026, 10, 30, 12, 0, 0, 123456789, time.FixedZone("MSK", 3*60*60))
	require.NoError(t, store.Create(ctx, stats.Response{
		Date:          legacyDate.Add(time.Hour),
		OperationType: stats.OnTextOperationType,
		ChatIDHash:    []byte{1},
		UserIDHash:    []byte{2},
		Extra:         &stats.ResponseExtra{TextGenerationType: message.AiGenerationStrategy},
	}))

	total, err := store.GetTotalStat(ctx)
	require.NoError(t, err)
	require.True(t, legacyDate.Equal(total.OldestDate))

	daily, err := store.GetDetailedStat(ctx, legacyDate)
	require.NoError(t, err)
	require.Len(t, daily, 1)
	require.EqualValues(t, 2, daily[0].ByOpTypeStat[stats.OnTextOperationType])
	require.EqualValues(t, 2, daily[0].ByGenTypeStat[message.AiGenerationStrategy])
}
