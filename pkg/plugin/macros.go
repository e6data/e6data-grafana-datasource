package plugin

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/data/sqlutil"
	"github.com/grafana/sqlds/v4"
)

// e6Macros returns the e6data-specific macro implementations. They override the
// sqlds/sqlutil defaults where the e6data SQL dialect differs and add the
// $__timeGroupAlias / $__unixEpoch* macros sqlds does not provide.
//
// NOTE: the time-grouping SQL targets e6data's Spark/Trino-compatible functions
// (from_unixtime / to_unix_timestamp); validate against the engine and adjust
// timeGroupExpr if the dialect differs.
func e6Macros() sqlds.Macros {
	return sqlds.Macros{
		"timeFilter":      macroTimeFilter,
		"timeFrom":        macroTimeFrom,
		"timeTo":          macroTimeTo,
		"timeGroup":       macroTimeGroup,
		"timeGroupAlias":  macroTimeGroupAlias,
		"unixEpochFilter": macroUnixEpochFilter,
		"unixEpochFrom":   macroUnixEpochFrom,
		"unixEpochTo":     macroUnixEpochTo,
	}
}

func fromTo(q *sqlutil.Query) (time.Time, time.Time) {
	return q.TimeRange.From.UTC(), q.TimeRange.To.UTC()
}

func requireColumn(args []string, macro string) (string, error) {
	if len(args) < 1 || strings.TrimSpace(args[0]) == "" {
		return "", fmt.Errorf("%s requires a column argument", macro)
	}
	return strings.TrimSpace(args[0]), nil
}

func macroTimeFilter(q *sqlutil.Query, args []string) (string, error) {
	col, err := requireColumn(args, "$__timeFilter")
	if err != nil {
		return "", err
	}
	from, to := fromTo(q)
	return fmt.Sprintf("%s >= %s AND %s <= %s", col, tsLiteral(from), col, tsLiteral(to)), nil
}

func macroTimeFrom(q *sqlutil.Query, _ []string) (string, error) {
	from, _ := fromTo(q)
	return tsLiteral(from), nil
}

func macroTimeTo(q *sqlutil.Query, _ []string) (string, error) {
	_, to := fromTo(q)
	return tsLiteral(to), nil
}

func macroUnixEpochFilter(q *sqlutil.Query, args []string) (string, error) {
	col, err := requireColumn(args, "$__unixEpochFilter")
	if err != nil {
		return "", err
	}
	from, to := fromTo(q)
	return fmt.Sprintf("%s >= %d AND %s <= %d", col, from.Unix(), col, to.Unix()), nil
}

func macroUnixEpochFrom(q *sqlutil.Query, _ []string) (string, error) {
	from, _ := fromTo(q)
	return strconv.FormatInt(from.Unix(), 10), nil
}

func macroUnixEpochTo(q *sqlutil.Query, _ []string) (string, error) {
	_, to := fromTo(q)
	return strconv.FormatInt(to.Unix(), 10), nil
}

func macroTimeGroup(_ *sqlutil.Query, args []string) (string, error) {
	if len(args) != 2 {
		return "", fmt.Errorf("$__timeGroup requires (column, interval)")
	}
	return timeGroupExpr(args[0], args[1])
}

func macroTimeGroupAlias(q *sqlutil.Query, args []string) (string, error) {
	expr, err := macroTimeGroup(q, args)
	if err != nil {
		return "", err
	}
	return expr + ` AS "time"`, nil
}

func tsLiteral(t time.Time) string {
	return "TIMESTAMP '" + t.Format("2006-01-02 15:04:05.000000") + "'"
}

// timeGroupExpr buckets a timestamp column into fixed-width intervals using
// e6data's Spark/Trino-compatible functions.
func timeGroupExpr(column, interval string) (string, error) {
	col := strings.TrimSpace(column)
	if col == "" {
		return "", fmt.Errorf("$__timeGroup: empty column")
	}
	secs, err := intervalToSeconds(strings.Trim(strings.TrimSpace(interval), "'"))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("from_unixtime(floor(to_unix_timestamp(%s) / %d) * %d)", col, secs, secs), nil
}

// intervalToSeconds parses "30s", "1m", "5m", "1h", "1d", "1w", or a bare number
// of seconds into seconds.
func intervalToSeconds(interval string) (int64, error) {
	s := strings.TrimSpace(interval)
	if s == "" {
		return 0, fmt.Errorf("$__timeGroup: empty interval")
	}
	unitMul := int64(1)
	if last := s[len(s)-1]; last < '0' || last > '9' {
		switch last {
		case 's':
			unitMul = 1
		case 'm':
			unitMul = 60
		case 'h':
			unitMul = 3600
		case 'd':
			unitMul = 86400
		case 'w':
			unitMul = 604800
		default:
			return 0, fmt.Errorf("$__timeGroup: unsupported interval unit %q", string(last))
		}
		s = s[:len(s)-1]
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 {
		return 0, fmt.Errorf("$__timeGroup: invalid interval %q", interval)
	}
	return n * unitMul, nil
}
