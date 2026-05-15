package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/cldsty/log-parser/internal/domain"
)

// Repository stores and reads parsed log data.
type Repository struct {
	db *sql.DB
}

// NewRepository creates a Repository backed by db.
func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// CreateProcessingLog creates a logs row with processing status.
func (r *Repository) CreateProcessingLog(ctx context.Context, filePath string) (domain.Log, error) {
	var logRecord domain.Log
	err := r.db.QueryRowContext(
		ctx,
		`INSERT INTO logs (file_path, status) VALUES ($1, $2)
		 RETURNING id, file_path, status, node_count, port_count, error, uploaded_at, parsed_at`,
		filePath,
		domain.LogStatusProcessing,
	).Scan(
		&logRecord.ID,
		&logRecord.FilePath,
		&logRecord.Status,
		&logRecord.NodeCount,
		&logRecord.PortCount,
		&logRecord.Error,
		&logRecord.UploadedAt,
		&logRecord.ParsedAt,
	)
	if err != nil {
		return domain.Log{}, fmt.Errorf("create processing log: %w", err)
	}

	return logRecord, nil
}

// SaveParsedLogData saves parsed child rows and marks the log as parsed.
func (r *Repository) SaveParsedLogData(ctx context.Context, logID int64, parsed domain.ParsedLog) (domain.Log, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return domain.Log{ID: logID}, fmt.Errorf("begin save parsed log transaction: %w", err)
	}

	defer func() {
		_ = tx.Rollback()
	}()

	nodeIDs, err := insertNodes(ctx, tx, logID, parsed.Nodes)
	if err != nil {
		return domain.Log{ID: logID}, err
	}

	if err := insertPorts(ctx, tx, logID, parsed.Ports, nodeIDs); err != nil {
		return domain.Log{ID: logID}, err
	}

	if err := insertSwitches(ctx, tx, logID, parsed.Switches, nodeIDs); err != nil {
		return domain.Log{ID: logID}, err
	}
	if err := insertNodeInfos(ctx, tx, logID, parsed.NodeInfos, nodeIDs); err != nil {
		return domain.Log{ID: logID}, err
	}
	if err := insertSharpInfos(ctx, tx, logID, parsed.SharpInfos, nodeIDs); err != nil {
		return domain.Log{ID: logID}, err
	}
	if err := tx.Commit(); err != nil {
		return domain.Log{ID: logID}, fmt.Errorf("commit save parsed log transaction: %w", err)
	}

	parsedAt := time.Now().UTC()
	if err := r.markLogParsed(ctx, logID, len(parsed.Nodes), len(parsed.Ports), parsedAt); err != nil {
		return domain.Log{ID: logID}, err
	}

	return r.GetLog(ctx, logID)
}

func insertNodes(ctx context.Context, tx *sql.Tx, logID int64, nodes []domain.Node) (map[string]int64, error) {
	nodeIDs := make(map[string]int64, len(nodes))
	for _, node := range nodes {
		var id int64
		err := tx.QueryRowContext(
			ctx,
			`INSERT INTO nodes (
				log_id, description, num_ports, type, raw_type, class_version,
				base_version, system_image_guid, node_guid, port_guid
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
			RETURNING id`,
			logID,
			node.Description,
			node.NumPorts,
			node.Type,
			node.RawType,
			node.ClassVersion,
			node.BaseVersion,
			node.SystemImageGUID,
			node.NodeGUID,
			node.PortGUID,
		).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("insert node %s: %w", node.NodeGUID, err)
		}

		nodeIDs[node.NodeGUID] = id
	}

	return nodeIDs, nil
}

func insertPorts(
	ctx context.Context,
	tx *sql.Tx,
	logID int64,
	ports []domain.Port,
	nodeIDs map[string]int64,
) error {
	for _, port := range ports {

		nodeID, ok := nodeIDs[port.NodeGUID]
		if !ok {
			return fmt.Errorf("port %s:%d references unknown node %s", port.NodeGUID, port.PortNum, port.NodeGUID)
		}

		rawAttributes, err := marshalAttributes(port.RawAttributes)
		if err != nil {
			return fmt.Errorf("marshal raw attributes for port %s:%d: %w", port.NodeGUID, port.PortNum, err)
		}

		var id int64
		err = tx.QueryRowContext(
			ctx,
			`INSERT INTO ports (
				log_id, node_id, node_guid, port_guid, port_num, lid, local_port_num,
				port_state, port_phy_state, link_width_active, link_width_supported,
				link_width_enabled, link_speed_active, link_speed_supported,
				link_speed_enabled, raw_attributes
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16)
			RETURNING id`,
			logID,
			nodeID,
			port.NodeGUID,
			port.PortGUID,
			port.PortNum,
			port.LID,
			port.LocalPortNum,
			port.PortState,
			port.PortPhyState,
			port.LinkWidthActive,
			port.LinkWidthSupported,
			port.LinkWidthEnabled,
			port.LinkSpeedActive,
			port.LinkSpeedSupported,
			port.LinkSpeedEnabled,
			rawAttributes,
		).Scan(&id)
		if err != nil {
			return fmt.Errorf("insert port %s:%d: %w", port.NodeGUID, port.PortNum, err)
		}
	}

	return nil
}

func insertSwitches(ctx context.Context, tx *sql.Tx, logID int64, switches []domain.SwitchInfo, nodeIDs map[string]int64) error {
	for _, switchInfo := range switches {
		nodeID, ok := nodeIDs[switchInfo.NodeGUID]
		if !ok {
			return fmt.Errorf("switch info references unknown node %s", switchInfo.NodeGUID)
		}

		rawAttributes, err := marshalAttributes(switchInfo.RawAttributes)
		if err != nil {
			return fmt.Errorf("marshal raw attributes for switch %s: %w", switchInfo.NodeGUID, err)
		}

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO switches (
				log_id, node_id, node_guid, linear_fdb_cap, random_fdb_cap,
				mcast_fdb_cap, linear_fdb_top, mcast_fdb_top, raw_attributes
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			logID,
			nodeID,
			switchInfo.NodeGUID,
			switchInfo.LinearFDBCap,
			switchInfo.RandomFDBCap,
			switchInfo.MCastFDBCap,
			switchInfo.LinearFDBTop,
			switchInfo.MCastFDBTop,
			rawAttributes,
		); err != nil {
			return fmt.Errorf("insert switch info %s: %w", switchInfo.NodeGUID, err)
		}
	}

	return nil
}

func insertNodeInfos(ctx context.Context, tx *sql.Tx, logID int64, infos []domain.NodeInfo, nodeIDs map[string]int64) error {
	for _, info := range infos {
		nodeID, ok := nodeIDs[info.NodeGUID]
		if !ok {
			return fmt.Errorf("node info references unknown node %s", info.NodeGUID)
		}

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO nodes_info (
				log_id, node_id, node_guid, serial_number, part_number, revision, product_name
			) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			logID,
			nodeID,
			info.NodeGUID,
			info.SerialNumber,
			info.PartNumber,
			info.Revision,
			info.ProductName,
		); err != nil {
			return fmt.Errorf("insert node info %s: %w", info.NodeGUID, err)
		}
	}

	return nil
}

func insertSharpInfos(ctx context.Context, tx *sql.Tx, logID int64, infos []domain.SharpInfo, nodeIDs map[string]int64) error {
	for _, info := range infos {
		rawAttributes, err := marshalAttributes(info.RawAttributes)
		if err != nil {
			return fmt.Errorf("marshal raw attributes for sharp info %s: %w", info.SwitchGUID, err)
		}

		var nullableNodeID any
		if nodeID, ok := findSharpNodeID(info.SwitchGUID, nodeIDs); ok {
			nullableNodeID = nodeID
		}

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO sharp_infos (
				log_id, node_id, switch_guid, endianness, enable_endianness_per_job,
				reproducibility_disable, raw_attributes
			) VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			logID,
			nullableNodeID,
			info.SwitchGUID,
			info.Endianness,
			info.EnableEndiannessPerJob,
			info.ReproducibilityDisable,
			rawAttributes,
		); err != nil {
			return fmt.Errorf("insert sharp info %s: %w", info.SwitchGUID, err)
		}
	}

	return nil
}

func (r *Repository) markLogParsed(ctx context.Context, logID int64, nodeCount, portCount int, parsedAt time.Time) error {
	_, err := r.db.ExecContext(
		ctx,
		`UPDATE logs
		 SET status = $1, node_count = $2, port_count = $3, error = '', parsed_at = $4
		 WHERE id = $5`,
		domain.LogStatusParsed,
		nodeCount,
		portCount,
		parsedAt,
		logID,
	)
	if err != nil {
		return fmt.Errorf("mark log parsed: %w", err)
	}

	return nil
}

// MarkLogFailed stores the failure status and message for a log.
func (r *Repository) MarkLogFailed(ctx context.Context, logID int64, message string) error {
	_, err := r.db.ExecContext(
		ctx,
		`UPDATE logs SET status = $1, error = $2 WHERE id = $3`,
		domain.LogStatusFailed,
		message,
		logID,
	)
	if err != nil {
		return fmt.Errorf("mark log failed: %w", err)
	}

	return nil
}

// Ping verifies that the repository database is reachable.
func (r *Repository) Ping(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

func marshalAttributes(attributes map[string]string) ([]byte, error) {
	if attributes == nil {
		attributes = map[string]string{}
	}

	return json.Marshal(attributes)
}

func findSharpNodeID(switchGUID string, nodeIDs map[string]int64) (int64, bool) {
	candidates := []string{
		switchGUID,
		"0x" + switchGUID,
		strings.TrimPrefix(switchGUID, "0x"),
	}

	for _, candidate := range candidates {
		if id, ok := nodeIDs[candidate]; ok {
			return id, true
		}
	}

	return 0, false
}
