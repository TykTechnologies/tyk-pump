package pumps

import (
	"context"
	"path/filepath"
	"testing"
	"time"

	"github.com/TykTechnologies/tyk-pump/analytics"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gorm_logger "gorm.io/gorm/logger"
)

func rawRecords(n int) []interface{} {
	ts := time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC)
	data := make([]interface{}, n)
	for i := range data {
		data[i] = analytics.AnalyticsRecord{APIID: "api1", OrgID: "org1", ResponseCode: 200, TimeStamp: ts}
	}
	return data
}

// A failed insert must reach the caller: the Pump then logs it instead of "Purged", and a
// Hybrid-fed MDCB can report it to the Data Plane. A missing table makes every insert fail.
func TestSQLPump_WriteData_ReturnsInsertErrors(t *testing.T) {
	db := setupTestDB(t)
	pmp := &SQLPump{db: db}
	pmp.SQLConf = &SQLConf{BatchSize: 2}
	pmp.log = log.WithField("prefix", SQLPrefix)

	err := pmp.WriteData(context.Background(), rawRecords(3))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to write 3 of 3 records")

	require.NoError(t, db.AutoMigrate(&analytics.AnalyticsRecord{}))
	require.NoError(t, pmp.WriteData(context.Background(), rawRecords(3)))
	var count int64
	db.Model(&analytics.AnalyticsRecord{}).Count(&count)
	assert.Equal(t, int64(3), count)
}

// A read-only database keeps the tables, so a sharded pump's table check passes and only the
// insert fails: that insert error must still reach the caller, with and without sharding.
func TestSQLPump_WriteData_ReadOnlyDatabaseReturnsInsertErrors(t *testing.T) {
	path := filepath.Join(t.TempDir(), "analytics.db")
	rw, err := gorm.Open(sqlite.Open(path), &gorm.Config{Logger: gorm_logger.Default.LogMode(gorm_logger.Silent)})
	require.NoError(t, err)
	require.NoError(t, rw.AutoMigrate(&analytics.AnalyticsRecord{}))
	require.NoError(t, rw.Table(analytics.SQLTable+"_20250615").AutoMigrate(&analytics.AnalyticsRecord{}))
	sqlDB, err := rw.DB()
	require.NoError(t, err)
	require.NoError(t, sqlDB.Close())

	for _, sharded := range []bool{false, true} {
		t.Run(map[bool]string{false: "not sharded", true: "sharded"}[sharded], func(t *testing.T) {
			ro, err := gorm.Open(sqlite.Open("file:"+path+"?mode=ro"), &gorm.Config{Logger: gorm_logger.Default.LogMode(gorm_logger.Silent)})
			require.NoError(t, err)
			pmp := &SQLPump{db: ro}
			pmp.SQLConf = &SQLConf{BatchSize: 2, TableSharding: sharded}
			pmp.log = log.WithField("prefix", SQLPrefix)

			err = pmp.WriteData(context.Background(), rawRecords(3))
			require.Error(t, err)
			assert.Contains(t, err.Error(), "failed to write 3 of 3 records")
			assert.Contains(t, err.Error(), "readonly")
		})
	}
}

func TestMCPSQLPump_WriteData_ReturnsInsertErrors(t *testing.T) {
	pump := newMCPSQLPumpWithSQLite(t, "", 100, false)
	require.NoError(t, pump.db.Migrator().DropTable(pump.tableName))

	ts := time.Date(2025, 6, 15, 10, 0, 0, 0, time.UTC)
	err := pump.WriteData(context.Background(), []interface{}{
		mcpRecord(ts, "tools/call", "tool", "weather", 200),
		mcpRecord(ts, "resources/read", "resource", "docs", 200),
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to write 2 of 2 records")
}

func TestGraphSQLPump_WriteData_ReturnsInsertErrors(t *testing.T) {
	pump := &GraphSQLPump{
		db:        setupTestDB(t).Table("missing_graph_table"),
		tableName: "missing_graph_table",
		Conf:      &GraphSQLConf{SQLConf: SQLConf{BatchSize: 100}},
	}
	pump.log = log.WithField("prefix", GraphSQLPrefix)

	rec := analytics.AnalyticsRecord{APIID: "api1", OrgID: "org1", TimeStamp: time.Now()}
	rec.GraphQLStats.IsGraphQL = true

	err := pump.WriteData(context.Background(), []interface{}{rec})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "failed to write 1 of 1 records")
}
