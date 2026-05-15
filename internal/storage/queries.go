package storage

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/cldsty/log-parser/internal/domain"
	"github.com/cldsty/log-parser/internal/topology"
)

// GetLog returns log metadata by id.
func (r *Repository) GetLog(ctx context.Context, logID int64) (domain.Log, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, file_path, status, node_count, port_count, error, uploaded_at, parsed_at
		 FROM logs
		 WHERE id = $1`,
		logID,
	)

	logRecord, err := scanLog(row)
	if err != nil {
		return domain.Log{}, fmt.Errorf("get log %d: %w", logID, err)
	}

	return logRecord, nil
}

// ListLogs returns recent log records.
func (r *Repository) ListLogs(ctx context.Context) ([]domain.Log, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, file_path, status, node_count, port_count, error, uploaded_at, parsed_at
		 FROM logs
		 ORDER BY id DESC
		 LIMIT 100`,
	)
	if err != nil {
		return nil, fmt.Errorf("list logs: %w", err)
	}
	defer rows.Close()

	var logs []domain.Log
	for rows.Next() {
		logRecord, err := scanLog(rows)
		if err != nil {
			return nil, fmt.Errorf("scan log: %w", err)
		}
		logs = append(logs, logRecord)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate logs: %w", err)
	}

	return logs, nil
}

// GetNode returns a node by database id.
func (r *Repository) GetNode(ctx context.Context, nodeID int64) (domain.Node, error) {
	row := r.db.QueryRowContext(
		ctx,
		`SELECT id, log_id, description, num_ports, type, raw_type, class_version,
		        base_version, system_image_guid, node_guid, port_guid
		 FROM nodes
		 WHERE id = $1`,
		nodeID,
	)

	node, err := scanNode(row)
	if err != nil {
		return domain.Node{}, fmt.Errorf("get node %d: %w", nodeID, err)
	}

	return node, nil
}

// GetPortsByNode returns ports for a node.
func (r *Repository) GetPortsByNode(ctx context.Context, nodeID int64) ([]domain.Port, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, log_id, node_id, node_guid, port_guid, port_num, lid, local_port_num,
		        port_state, port_phy_state, link_width_active, link_width_supported,
		        link_width_enabled, link_speed_active, link_speed_supported,
		        link_speed_enabled, raw_attributes
		 FROM ports
		 WHERE node_id = $1
		 ORDER BY port_num`,
		nodeID,
	)
	if err != nil {
		return nil, fmt.Errorf("get ports by node %d: %w", nodeID, err)
	}
	defer rows.Close()

	ports, err := scanPorts(rows)
	if err != nil {
		return nil, err
	}

	return ports, nil
}

// GetTopology returns the topology graph for a log.
func (r *Repository) GetTopology(ctx context.Context, logID int64) (domain.TopologyGraph, error) {
	nodes, err := r.getNodesByLog(ctx, logID)
	if err != nil {
		return domain.TopologyGraph{}, err
	}
	if len(nodes) == 0 {
		return domain.TopologyGraph{}, sql.ErrNoRows
	}

	ports, err := r.getPortsByLog(ctx, logID)
	if err != nil {
		return domain.TopologyGraph{}, err
	}

	graph, err := topology.BuildGraph(logID, nodes, ports)
	if err != nil {
		return domain.TopologyGraph{}, fmt.Errorf("build topology graph: %w", err)
	}

	return graph, nil
}

func (r *Repository) getNodesByLog(ctx context.Context, logID int64) ([]domain.Node, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, log_id, description, num_ports, type, raw_type, class_version,
		        base_version, system_image_guid, node_guid, port_guid
		 FROM nodes
		 WHERE log_id = $1
		 ORDER BY id`,
		logID,
	)
	if err != nil {
		return nil, fmt.Errorf("get nodes by log %d: %w", logID, err)
	}
	defer rows.Close()

	var nodes []domain.Node
	for rows.Next() {
		node, err := scanNode(rows)
		if err != nil {
			return nil, fmt.Errorf("scan node: %w", err)
		}
		nodes = append(nodes, node)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate nodes: %w", err)
	}

	return nodes, nil
}

func (r *Repository) getPortsByLog(ctx context.Context, logID int64) ([]domain.Port, error) {
	rows, err := r.db.QueryContext(
		ctx,
		`SELECT id, log_id, node_id, node_guid, port_guid, port_num, lid, local_port_num,
		        port_state, port_phy_state, link_width_active, link_width_supported,
		        link_width_enabled, link_speed_active, link_speed_supported,
		        link_speed_enabled, raw_attributes
		 FROM ports
		 WHERE log_id = $1
		 ORDER BY node_guid, port_num`,
		logID,
	)
	if err != nil {
		return nil, fmt.Errorf("get ports by log %d: %w", logID, err)
	}
	defer rows.Close()

	return scanPorts(rows)
}

type scanner interface {
	Scan(dest ...any) error
}

func scanLog(row scanner) (domain.Log, error) {
	var logRecord domain.Log
	var parsedAt sql.NullTime
	if err := row.Scan(
		&logRecord.ID,
		&logRecord.FilePath,
		&logRecord.Status,
		&logRecord.NodeCount,
		&logRecord.PortCount,
		&logRecord.Error,
		&logRecord.UploadedAt,
		&parsedAt,
	); err != nil {
		return domain.Log{}, err
	}
	if parsedAt.Valid {
		logRecord.ParsedAt = &parsedAt.Time
	}

	return logRecord, nil
}

func scanNode(row scanner) (domain.Node, error) {
	var node domain.Node
	if err := row.Scan(
		&node.ID,
		&node.LogID,
		&node.Description,
		&node.NumPorts,
		&node.Type,
		&node.RawType,
		&node.ClassVersion,
		&node.BaseVersion,
		&node.SystemImageGUID,
		&node.NodeGUID,
		&node.PortGUID,
	); err != nil {
		return domain.Node{}, err
	}

	return node, nil
}

func scanPorts(rows *sql.Rows) ([]domain.Port, error) {
	var ports []domain.Port
	for rows.Next() {
		var port domain.Port
		var rawAttributes []byte
		if err := rows.Scan(
			&port.ID,
			&port.LogID,
			&port.NodeID,
			&port.NodeGUID,
			&port.PortGUID,
			&port.PortNum,
			&port.LID,
			&port.LocalPortNum,
			&port.PortState,
			&port.PortPhyState,
			&port.LinkWidthActive,
			&port.LinkWidthSupported,
			&port.LinkWidthEnabled,
			&port.LinkSpeedActive,
			&port.LinkSpeedSupported,
			&port.LinkSpeedEnabled,
			&rawAttributes,
		); err != nil {
			return nil, fmt.Errorf("scan port: %w", err)
		}
		if err := json.Unmarshal(rawAttributes, &port.RawAttributes); err != nil {
			return nil, fmt.Errorf("unmarshal port raw attributes: %w", err)
		}

		ports = append(ports, port)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate ports: %w", err)
	}

	return ports, nil
}
