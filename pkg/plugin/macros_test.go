package plugin

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/data/sqlutil"
)

var (
	testFrom = time.Date(2026, 5, 29, 0, 0, 0, 0, time.UTC)
	testTo   = time.Date(2026, 5, 29, 1, 0, 0, 0, time.UTC)
)

func q() *sqlutil.Query {
	return &sqlutil.Query{TimeRange: backend.TimeRange{From: testFrom, To: testTo}, Interval: 15 * time.Second}
}

func TestE6MacrosRegistered(t *testing.T) {
	m := e6Macros()
	for _, name := range []string{"timeFilter", "timeFrom", "timeTo", "timeGroup", "timeGroupAlias", "unixEpochFilter", "unixEpochFrom", "unixEpochTo"} {
		if _, ok := m[name]; !ok {
			t.Fatalf("macro %q not registered", name)
		}
	}
}

func TestMacroTimeFilter(t *testing.T) {
	out, err := macroTimeFilter(q(), []string{"ts"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, "ts >= TIMESTAMP '2026-05-29 00:00:00.000000'") ||
		!strings.Contains(out, "ts <= TIMESTAMP '2026-05-29 01:00:00.000000'") {
		t.Fatalf("unexpected: %s", out)
	}
	if _, err := macroTimeFilter(q(), nil); err == nil {
		t.Fatal("expected error for missing column")
	}
}

func TestMacroTimeFromTo(t *testing.T) {
	from, _ := macroTimeFrom(q(), nil)
	to, _ := macroTimeTo(q(), nil)
	if from != "TIMESTAMP '2026-05-29 00:00:00.000000'" || to != "TIMESTAMP '2026-05-29 01:00:00.000000'" {
		t.Fatalf("from=%s to=%s", from, to)
	}
}

func TestMacroTimeGroup(t *testing.T) {
	out, err := macroTimeGroup(q(), []string{"ts", "1m"})
	if err != nil {
		t.Fatal(err)
	}
	if out != "from_unixtime(floor(to_unix_timestamp(ts) / 60) * 60)" {
		t.Fatalf("unexpected: %s", out)
	}
	alias, _ := macroTimeGroupAlias(q(), []string{"ts", "5m"})
	if !strings.HasSuffix(alias, `AS "time"`) || !strings.Contains(alias, "/ 300) * 300") {
		t.Fatalf("alias: %s", alias)
	}
	if _, err := macroTimeGroup(q(), []string{"ts"}); err == nil {
		t.Fatal("expected error for missing interval")
	}
	if _, err := macroTimeGroup(q(), []string{"ts", "bogus"}); err == nil {
		t.Fatal("expected error for bad interval")
	}
}

func TestMacroUnixEpoch(t *testing.T) {
	out, err := macroUnixEpochFilter(q(), []string{"epoch"})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out, fmt.Sprintf("epoch >= %d", testFrom.Unix())) {
		t.Fatalf("unexpected: %s", out)
	}
	from, _ := macroUnixEpochFrom(q(), nil)
	if from != fmt.Sprintf("%d", testFrom.Unix()) {
		t.Fatalf("from = %s", from)
	}
}

func TestIntervalToSeconds(t *testing.T) {
	cases := map[string]int64{"30s": 30, "1m": 60, "5m": 300, "1h": 3600, "2d": 172800, "1w": 604800, "120": 120}
	for in, want := range cases {
		got, err := intervalToSeconds(in)
		if err != nil || got != want {
			t.Fatalf("intervalToSeconds(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	if _, err := intervalToSeconds("xx"); err == nil {
		t.Fatal("expected error")
	}
}
