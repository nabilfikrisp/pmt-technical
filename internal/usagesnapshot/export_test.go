package usagesnapshot

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"pmt-technical/internal/modules/usages"
	"pmt-technical/internal/testutil"
)

func TestExportPostgres(t *testing.T) {
	t.Parallel()
	config := testutil.MigratePostgres(t, os.DirFS("../../migrations/psql"))
	pool := testutil.OpenPostgres(t, t.Context(), config)
	repo := usages.NewRepo(pool)
	_, err := pool.Exec(t.Context(), `
		INSERT INTO usages (subscriber_id, call_minutes, sms_count, data_usage_mb, "timestamp")
		VALUES ('SUB01', 3, 4, 9223372036854775807, '2025-08-02 08:00:00.123456+07')`)
	if err != nil {
		t.Fatal(err)
	}
	at := time.Date(2025, time.August, 1, 17, 0, 0, 0, time.UTC)

	t.Run("exports seeded and newly recorded usage", func(t *testing.T) {
		dir := t.TempDir()
		path := snapshotPath(dir, at, nil)
		count, err := export(t.Context(), repo, path, nil)
		if err != nil {
			t.Fatal(err)
		}
		wantPath := filepath.Join(dir, "usage_2025-08-02_000000_WIB.csv")
		if path != wantPath || count != 9 {
			t.Fatalf("export = %s, %d rows, want %s and 9 rows", path, count, wantPath)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		const want = `subscriberId,callMinutes,smsCount,dataUsageMB,timestampUtc
SUB01,3,4,9223372036854775807,2025-08-02 01:00:00.123456
SUB02,85,18,5800,2025-08-01 12:00:00
SUB01,35,8,1200,2025-08-01 12:00:00
SUB06,25,6,700,2025-08-01 08:00:00
SUB05,70,15,5000,2025-08-01 08:00:00
SUB04,150,30,9000,2025-08-01 08:00:00
SUB03,20,5,500,2025-08-01 08:00:00
SUB02,90,20,6000,2025-08-01 08:00:00
SUB01,40,10,1500,2025-08-01 08:00:00
`
		if string(data) != want {
			t.Fatalf("CSV =\n%s\nwant:\n%s", data, want)
		}
	})

	t.Run("includes the window start and excludes the cutoff", func(t *testing.T) {
		_, err := pool.Exec(t.Context(), `
			INSERT INTO usages (subscriber_id, call_minutes, sms_count, data_usage_mb, "timestamp")
			VALUES ('SUB01', 1, 0, 0, '2025-08-01 07:59:59.999999+07'),
			       ('SUB01', 2, 0, 0, '2025-08-01 08:00:00+07'),
			       ('SUB01', 3, 0, 0, '2025-08-01 11:59:59.999999+07'),
			       ('SUB01', 4, 0, 0, '2025-08-01 12:00:00+07')`)
		if err != nil {
			t.Fatal(err)
		}
		at := time.Date(2025, time.August, 1, 12, 1, 0, 0, wib)
		window, err := snapshotWindow(at, "12:00")
		if err != nil {
			t.Fatal(err)
		}
		dir := t.TempDir()
		path := snapshotPath(dir, at, window)
		count, err := export(t.Context(), repo, path, window)
		if err != nil {
			t.Fatal(err)
		}
		wantPath := filepath.Join(dir, "usage_window_2025-08-01_120000_WIB.csv")
		if path != wantPath || count != 2 {
			t.Fatalf("export = %s, %d rows, want %s and 2 rows", path, count, wantPath)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		const want = `subscriberId,callMinutes,smsCount,dataUsageMB,timestampUtc
SUB01,3,0,0,2025-08-01 04:59:59.999999
SUB01,2,0,0,2025-08-01 01:00:00
`
		if string(data) != want {
			t.Fatalf("CSV =\n%s\nwant:\n%s", data, want)
		}
	})

	t.Run("database failure leaves no output file", func(t *testing.T) {
		pool.Close()
		dir := t.TempDir()
		path := snapshotPath(dir, at, nil)
		if _, err := export(t.Context(), repo, path, nil); err == nil {
			t.Fatal("export with a closed connection pool succeeded")
		}
		entries, err := os.ReadDir(dir)
		if err != nil || len(entries) != 0 {
			t.Fatalf("snapshot directory = %v, err = %v, want empty directory", entries, err)
		}
	})
}
