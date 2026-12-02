package sqlite

import (
	"net/url"
	"strings"

	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
)

// Сохраняем режим синхронизации, формат дат и таймаут блокировки прежнего драйвера.
const (
	connectionOptions  = "_pragma=synchronous(NORMAL)&_time_format=sqlite"
	defaultBusyTimeout = "&_pragma=busy_timeout(5000)"
)

func DSN(path string) string {
	_, rawQuery, hasQuery := strings.Cut(path, "?")
	if !hasQuery {
		return path + "?" + connectionOptions + defaultBusyTimeout
	}

	query, _ := url.ParseQuery(rawQuery) // Ошибку разбора исходного запроса вернёт драйвер.
	if query.Has("_busy_timeout") || query.Has("_timeout") {
		return path + "&" + connectionOptions
	}
	return path + "&" + connectionOptions + defaultBusyTimeout
}

func Open(path string) (*sqlx.DB, error) {
	return sqlx.Open("sqlite", DSN(path))
}
