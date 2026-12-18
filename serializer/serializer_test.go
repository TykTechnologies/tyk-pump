package serializer

import (
	"math/rand"
	"testing"
	"time"

	"github.com/TykTechnologies/tyk-pump/analytics"
	"github.com/TykTechnologies/tyk-pump/analytics/demo"
	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/sirupsen/logrus"
	logrustest "github.com/sirupsen/logrus/hooks/test"
	"github.com/stretchr/testify/assert"
)

func TestSerializer_Encode(t *testing.T) {
	tcs := []struct {
		testName   string
		serializer AnalyticsSerializer
	}{
		{
			testName:   "msgpack",
			serializer: NewAnalyticsSerializer(MSGP_SERIALIZER),
		},
		{
			testName:   "protobuf",
			serializer: NewAnalyticsSerializer(PROTOBUF_SERIALIZER),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.testName, func(t *testing.T) {
			record := analytics.AnalyticsRecord{
				APIID: "api_1",
				OrgID: "org_1",
			}

			bytes, err := tc.serializer.Encode(&record)

			assert.Equal(t, nil, err)
			assert.NotEqual(t, 0, len(bytes))
		})
	}
}

func TestSerializer_Decode(t *testing.T) {
	tcs := []struct {
		testName   string
		serializer AnalyticsSerializer
	}{
		{
			testName:   "msgpack",
			serializer: NewAnalyticsSerializer(MSGP_SERIALIZER),
		},
		{
			testName:   "protobuf",
			serializer: NewAnalyticsSerializer(PROTOBUF_SERIALIZER),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.testName, func(t *testing.T) {
			record := analytics.AnalyticsRecord{
				APIID: "api_1",
				OrgID: "org_1",
				// The canonical way to strip a monotonic clock reading is to use t = t.Round(0)
				ExpireAt:  time.Now().Add(time.Hour).Round(0),
				TimeStamp: time.Now().Round(0),
			}

			bytes, _ := tc.serializer.Encode(&record)
			newRecord := &analytics.AnalyticsRecord{}

			err := tc.serializer.Decode(bytes, newRecord)
			if err != nil {
				t.Fatal(err)
			}

			recordsAreEqual := cmp.Equal(record, *newRecord, cmpopts.IgnoreUnexported(analytics.AnalyticsRecord{}))
			assert.Equal(t, true, recordsAreEqual, "records should be equal after decoding")
		})
	}
}

func TestSerializer_MCPStats_Roundtrip(t *testing.T) {
	tcs := []struct {
		testName   string
		serializer AnalyticsSerializer
	}{
		{
			testName:   "msgpack",
			serializer: NewAnalyticsSerializer(MSGP_SERIALIZER),
		},
		{
			testName:   "protobuf",
			serializer: NewAnalyticsSerializer(PROTOBUF_SERIALIZER),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.testName, func(t *testing.T) {
			record := analytics.AnalyticsRecord{
				APIID:    "api_1",
				OrgID:    "org_1",
				ExpireAt: time.Now().Add(time.Hour).Round(0),
				MCPStats: analytics.MCPStats{
					IsMCP:                    true,
					JSONRPCMethod:            "tools/call",
					PrimitiveType:            "tool",
					PrimitiveName:            "get_weather",
					EffectiveProtocolVersion: "2026-07-28",
					DeclaredProtocolVersion:  "2026-07-28",
					ProtocolVersionSource:    "header_body",
					JSONRPCErrorCode:         -33002,
					AggregatorAPIID:          "company-tools",
				},
			}

			encoded, err := tc.serializer.Encode(&record)
			assert.NoError(t, err)

			decoded := &analytics.AnalyticsRecord{}
			err = tc.serializer.Decode(encoded, decoded)
			assert.NoError(t, err)

			assert.True(t, decoded.IsMCPRecord(), "decoded record should be identified as MCP")
			assert.Equal(t, record.MCPStats, decoded.MCPStats)
		})
	}
}

func TestSerializer_ProtobufOlderMCPRecordDefaultsProtocolContext(t *testing.T) {
	serializer := NewAnalyticsSerializer(PROTOBUF_SERIALIZER)
	record := analytics.AnalyticsRecord{
		MCPStats: analytics.MCPStats{
			IsMCP:         true,
			JSONRPCMethod: "tools/call",
		},
	}

	encoded, err := serializer.Encode(&record)
	assert.NoError(t, err)

	decoded := &analytics.AnalyticsRecord{}
	assert.NoError(t, serializer.Decode(encoded, decoded))
	assert.Empty(t, decoded.MCPStats.EffectiveProtocolVersion)
	assert.Empty(t, decoded.MCPStats.DeclaredProtocolVersion)
	assert.Empty(t, decoded.MCPStats.ProtocolVersionSource)
	assert.Empty(t, decoded.MCPStats.AggregatorAPIID)
}

func TestSerializer_NonMCP_NoMCPStats(t *testing.T) {
	serializer := NewAnalyticsSerializer(PROTOBUF_SERIALIZER)

	record := analytics.AnalyticsRecord{
		APIID: "api_1",
		OrgID: "org_1",
	}

	encoded, err := serializer.Encode(&record)
	assert.NoError(t, err)

	decoded := &analytics.AnalyticsRecord{}
	err = serializer.Decode(encoded, decoded)
	assert.NoError(t, err)

	assert.False(t, decoded.IsMCPRecord(), "non-MCP record should not be identified as MCP")
	assert.Equal(t, analytics.MCPStats{}, decoded.MCPStats)
}

func TestSerializer_GetSuffix(t *testing.T) {
	tcs := []struct {
		testName       string
		serializer     AnalyticsSerializer
		expectedSuffix string
	}{
		{
			testName:       "msgpack",
			serializer:     NewAnalyticsSerializer(MSGP_SERIALIZER),
			expectedSuffix: "",
		},
		{
			testName:       "protobuf",
			serializer:     NewAnalyticsSerializer(PROTOBUF_SERIALIZER),
			expectedSuffix: "_protobuf",
		},
	}

	for _, tc := range tcs {
		t.Run(tc.testName, func(t *testing.T) {
			assert.Equal(t, tc.expectedSuffix, tc.serializer.GetSuffix())
		})
	}
}

func TestSerializer_OriginalPathAndListenPathRoundTrip(t *testing.T) {
	tcs := []struct {
		testName   string
		serializer AnalyticsSerializer
	}{
		{
			testName:   "msgpack",
			serializer: NewAnalyticsSerializer(MSGP_SERIALIZER),
		},
		{
			testName:   "protobuf",
			serializer: NewAnalyticsSerializer(PROTOBUF_SERIALIZER),
		},
	}

	for _, tc := range tcs {
		t.Run(tc.testName, func(t *testing.T) {
			record := analytics.AnalyticsRecord{
				APIID:        "api_1",
				OrgID:        "org_1",
				Path:         "/upstream/widgets",
				OriginalPath: "/listen-path/widgets?page=2",
				ListenPath:   "/listen-path",
				ExpireAt:     time.Now().Add(time.Hour).Round(0),
				TimeStamp:    time.Now().Round(0),
			}

			encoded, err := tc.serializer.Encode(&record)
			assert.NoError(t, err)

			decoded := &analytics.AnalyticsRecord{}
			err = tc.serializer.Decode(encoded, decoded)
			assert.NoError(t, err)

			assert.Equal(t, "/listen-path/widgets?page=2", decoded.OriginalPath)
			assert.Equal(t, "/listen-path", decoded.ListenPath)
		})
	}
}

func Test_WithLogger(t *testing.T) {
	logger, hook := logrustest.NewNullLogger()
	logger.SetLevel(logrus.DebugLevel)

	t.Run("writes logs to provided logger in case MSGP_SERIALIZER", func(t *testing.T) {
		hook.Reset()
		_ = NewAnalyticsSerializer(MSGP_SERIALIZER, WithLogger(logger))
		assert.True(t, len(hook.AllEntries()) > 0)
	})

	t.Run("writes logs to provided logger in case PROTOBUF_SERIALIZER", func(t *testing.T) {
		hook.Reset()
		_ = NewAnalyticsSerializer(PROTOBUF_SERIALIZER, WithLogger(logger))
		assert.True(t, len(hook.AllEntries()) > 0)
	})

	t.Run("writes logs to provided logger in case wrong string", func(t *testing.T) {
		hook.Reset()
		_ = NewAnalyticsSerializer("dummy", WithLogger(logger))
		assert.True(t, len(hook.AllEntries()) > 0)
	})
}

func BenchmarkProtobufEncoding(b *testing.B) {
	serializer := NewAnalyticsSerializer(PROTOBUF_SERIALIZER)
	records := []analytics.AnalyticsRecord{
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
	}
	b.Helper()
	b.ReportAllocs()
	b.ResetTimer()
	var serialSize int

	for n := 0; n < b.N; n++ {
		record := records[rand.Intn(len(records))]
		bytes, _ := serializer.Encode(&record)
		serialSize += len(bytes)
	}
	b.ReportMetric(float64(serialSize)/float64(b.N), "B/serial")
}

func BenchmarkMsgpEncoding(b *testing.B) {
	serializer := NewAnalyticsSerializer(MSGP_SERIALIZER)
	records := []analytics.AnalyticsRecord{
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_1", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
		demo.GenerateRandomAnalyticRecord("org_2", true, 50),
	}
	b.Helper()
	b.ReportAllocs()
	b.ResetTimer()
	var serialSize int

	for n := 0; n < b.N; n++ {
		record := records[rand.Intn(len(records))]
		bytes, _ := serializer.Encode(&record)
		serialSize += len(bytes)
	}
	b.ReportMetric(float64(serialSize)/float64(b.N), "B/serial")
}
