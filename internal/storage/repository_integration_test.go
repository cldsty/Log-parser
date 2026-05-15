package storage

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/cldsty/log-parser/internal/domain"

	_ "github.com/lib/pq"
)

func TestRepositoryIntegrationSaveAndReadParsedLog(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer func() {
		_ = db.Close()
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping db: %v", err)
	}
	if err := NewMigrator(db, filepath.Join("..", "..", "migrations")).Up(ctx); err != nil {
		t.Fatalf("apply migrations: %v", err)
	}

	repository := NewRepository(db)
	parsed := domain.ParsedLog{
		Nodes: []domain.Node{
			{
				Description:     "HOST_1",
				NumPorts:        1,
				Type:            domain.NodeTypeHost,
				RawType:         1,
				ClassVersion:    1,
				BaseVersion:     1,
				SystemImageGUID: "0xhost1",
				NodeGUID:        "0xhost1",
				PortGUID:        "0xhost1",
			},
			{
				Description:     "SWITCH_1",
				NumPorts:        1,
				Type:            domain.NodeTypeSwitch,
				RawType:         2,
				ClassVersion:    1,
				BaseVersion:     1,
				SystemImageGUID: "0xswitch1",
				NodeGUID:        "0xswitch1",
				PortGUID:        "0xswitch1",
			},
		},
		Ports: []domain.Port{
			{
				NodeGUID:           "0xhost1",
				PortGUID:           "0xhost1",
				PortNum:            1,
				LID:                1,
				LocalPortNum:       1,
				PortState:          4,
				PortPhyState:       5,
				LinkWidthActive:    2,
				LinkWidthSupported: 19,
				LinkWidthEnabled:   19,
				LinkSpeedActive:    2048,
				LinkSpeedSupported: 3841,
				LinkSpeedEnabled:   3841,
				RawAttributes: map[string]string{
					"PortState": "4",
				},
			},
			{
				NodeGUID:           "0xswitch1",
				PortGUID:           "0xswitch1",
				PortNum:            1,
				LID:                2,
				LocalPortNum:       1,
				PortState:          4,
				PortPhyState:       5,
				LinkWidthActive:    2,
				LinkWidthSupported: 19,
				LinkWidthEnabled:   19,
				LinkSpeedActive:    2048,
				LinkSpeedSupported: 3841,
				LinkSpeedEnabled:   3841,
				RawAttributes: map[string]string{
					"PortState": "4",
				},
			},
		},
		Switches: []domain.SwitchInfo{
			{
				NodeGUID:      "0xswitch1",
				LinearFDBCap:  1,
				RandomFDBCap:  0,
				MCastFDBCap:   1,
				LinearFDBTop:  1,
				MCastFDBTop:   1,
				RawAttributes: map[string]string{},
			},
		},
		NodeInfos: []domain.NodeInfo{
			{
				NodeGUID:     "0xhost1",
				SerialNumber: "SN1",
				PartNumber:   "PN1",
				Revision:     "A",
				ProductName:  "Host",
			},
			{
				NodeGUID:     "0xswitch1",
				SerialNumber: "SN2",
				PartNumber:   "PN2",
				Revision:     "A",
				ProductName:  "Switch",
			},
		},
		SharpInfos: []domain.SharpInfo{
			{
				SwitchGUID:             "switch1",
				Endianness:             10,
				EnableEndiannessPerJob: 0,
				ReproducibilityDisable: 0,
				RawAttributes:          map[string]string{"SW_GUID": "switch1"},
			},
		},
	}

	logRecord, err := repository.CreateProcessingLog(ctx, "data/integration.zip")
	if err != nil {
		t.Fatalf("create processing log: %v", err)
	}
	logRecord, err = repository.SaveParsedLogData(ctx, logRecord.ID, parsed)
	if err != nil {
		t.Fatalf("save parsed log: %v", err)
	}
	t.Cleanup(func() {
		_, _ = db.ExecContext(context.Background(), `DELETE FROM logs WHERE id = $1`, logRecord.ID)
	})

	if logRecord.Status != domain.LogStatusParsed {
		t.Fatalf("expected parsed status, got %s", logRecord.Status)
	}

	storedLog, err := repository.GetLog(ctx, logRecord.ID)
	if err != nil {
		t.Fatalf("get log: %v", err)
	}
	if storedLog.NodeCount != 2 || storedLog.PortCount != 2 {
		t.Fatalf("unexpected counts: nodes=%d ports=%d", storedLog.NodeCount, storedLog.PortCount)
	}

	graph, err := repository.GetTopology(ctx, logRecord.ID)
	if err != nil {
		t.Fatalf("get topology: %v", err)
	}
	if len(graph.Nodes) != 2 || len(graph.Ports) != 2 || len(graph.Edges) != 2 {
		t.Fatalf("unexpected graph sizes: nodes=%d ports=%d edges=%d", len(graph.Nodes), len(graph.Ports), len(graph.Edges))
	}

	node, err := repository.GetNode(ctx, graph.Nodes[0].NodeID)
	if err != nil {
		t.Fatalf("get node: %v", err)
	}
	ports, err := repository.GetPortsByNode(ctx, node.ID)
	if err != nil {
		t.Fatalf("get ports: %v", err)
	}
	if len(ports) != 1 {
		t.Fatalf("expected 1 port, got %d", len(ports))
	}
}
