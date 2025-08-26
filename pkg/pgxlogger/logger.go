package pgxlogger

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
)

// QueryLogger реализует pgx.QueryTracer для логирования запросов
type QueryLogger struct {
	// LogArgs определяет, нужно ли логировать аргументы запроса
	LogArgs bool

	// SlowThreshold определяет порог для пометки "медленных" запросов
	SlowThreshold time.Duration

	// Color определяет, использовать ли цветной вывод
	Color bool
}

// New создает новый QueryLogger с настройками по умолчанию
func New() *QueryLogger {
	return &QueryLogger{
		LogArgs:       true,
		SlowThreshold: 100 * time.Millisecond,
		Color:         true,
	}
}

// queryData хранит данные запроса для передачи между методами трейсинга
type queryData struct {
	SQL  string
	Args []any
}

// TraceQueryStart запоминает время начала запроса и сохраняет SQL с аргументами
func (l *QueryLogger) TraceQueryStart(
	ctx context.Context,
	_ *pgx.Conn,
	data pgx.TraceQueryStartData,
) context.Context {
	// Сохраняем время начала
	ctx = context.WithValue(ctx, "start_time", time.Now())

	// Сохраняем SQL запрос и аргументы
	ctx = context.WithValue(ctx, "query_data", queryData{
		SQL:  data.SQL,
		Args: data.Args,
	})

	return ctx
}

// TraceQueryEnd логирует запрос с временем выполнения
func (l *QueryLogger) TraceQueryEnd(
	ctx context.Context,
	_ *pgx.Conn,
	data pgx.TraceQueryEndData,
) {
	startTime := ctx.Value("start_time").(time.Time)
	queryData := ctx.Value("query_data").(queryData)
	duration := time.Since(startTime)
	durationMs := float64(duration.Microseconds()) / 1000

	// Форматируем вывод
	query := queryData.SQL
	if l.LogArgs && len(queryData.Args) > 0 {
		query = fmt.Sprintf("%s | args: %v", query, queryData.Args)
	}

	// Форматируем время
	timeStr := fmt.Sprintf("[%.3fms]", durationMs)

	// Добавляем цвет и пометку для медленных запросов
	if l.Color {
		if duration > l.SlowThreshold {
			timeStr = fmt.Sprintf("\033[31m%s SLOW\033[0m", timeStr) // красный
		} else {
			timeStr = fmt.Sprintf("\033[34m%s\033[0m", timeStr) // синий
		}
	} else if duration > l.SlowThreshold {
		timeStr = fmt.Sprintf("%s SLOW", timeStr)
	}

	// Выводим запрос
	fmt.Fprintf(os.Stdout, "%s %s\n", timeStr, query)

	if data.Err != nil {
		fmt.Fprintf(os.Stdout, "ERROR: %v\n", data.Err)
	}
}
