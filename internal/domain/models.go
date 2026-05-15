package domain

import "time"

// LogStatus describes the processing state of an uploaded log archive.
type LogStatus string

const (
	// LogStatusProcessing means the archive record was created but not completed.
	LogStatusProcessing LogStatus = "processing"

	// LogStatusParsed means the archive was parsed and saved successfully.
	LogStatusParsed LogStatus = "parsed"

	// LogStatusFailed means parsing or saving failed.
	LogStatusFailed LogStatus = "failed"
)

// NodeType is the normalized type of an InfiniBand node.
type NodeType string

const (
	// NodeTypeHost identifies host nodes.
	NodeTypeHost NodeType = "host"

	// NodeTypeSwitch identifies switch nodes.
	NodeTypeSwitch NodeType = "switch"

	// NodeTypeUnknown is used for unsupported raw node types.
	NodeTypeUnknown NodeType = "unknown"
)

// EdgeType identifies a topology edge kind.
type EdgeType string

const (
	// EdgeTypeOwns links a node vertex to one of its port vertices.
	EdgeTypeOwns EdgeType = "owns"
)

// Log contains metadata for one parsed archive.
type Log struct {
	ID        int64
	FilePath  string
	Status    LogStatus
	NodeCount int
	PortCount int

	Error string

	UploadedAt time.Time

	ParsedAt *time.Time
}

// Node represents a row from the NODES section.
type Node struct {
	ID    int64
	LogID int64

	Description string

	NumPorts int

	Type NodeType

	RawType      int
	ClassVersion int
	BaseVersion  int

	SystemImageGUID string
	NodeGUID        string
	PortGUID        string
}

// Port represents a row from the PORTS section.
type Port struct {
	ID     int64
	LogID  int64
	NodeID int64

	NodeGUID string

	PortGUID string
	PortNum  int

	LID int

	LocalPortNum int

	PortState    int
	PortPhyState int

	LinkWidthActive    int
	LinkWidthSupported int
	LinkWidthEnabled   int
	LinkSpeedActive    int
	LinkSpeedSupported int
	LinkSpeedEnabled   int

	RawAttributes map[string]string
}

// SwitchInfo stores switch-specific data from the SWITCHES section.
type SwitchInfo struct {
	ID       int64
	LogID    int64
	NodeID   int64
	NodeGUID string

	LinearFDBCap int
	RandomFDBCap int
	MCastFDBCap  int
	LinearFDBTop int
	MCastFDBTop  int

	RawAttributes map[string]string
}

// NodeInfo stores inventory data from SYSTEM_GENERAL_INFORMATION.
type NodeInfo struct {
	ID       int64
	LogID    int64
	NodeID   int64
	NodeGUID string

	SerialNumber string
	PartNumber   string
	Revision     string
	ProductName  string
}

// SharpInfo stores one SW_GUID block from sharp_an_info.
type SharpInfo struct {
	ID     int64
	LogID  int64
	NodeID int64

	SwitchGUID string

	Endianness             int
	EnableEndiannessPerJob int
	ReproducibilityDisable int

	RawAttributes map[string]string
}

// ParsedLog is the combined parser output before database persistence.
type ParsedLog struct {
	Nodes      []Node
	Ports      []Port
	Switches   []SwitchInfo
	NodeInfos  []NodeInfo
	SharpInfos []SharpInfo
}

// TopologyGraph is the API model for a log topology.
type TopologyGraph struct {
	LogID int64
	Nodes []TopologyNode
	Ports []TopologyPort
	Edges []TopologyEdge
}

// TopologyNode is a graph vertex for a network node.
type TopologyNode struct {
	ID       string
	NodeID   int64
	GUID     string
	Name     string
	Type     NodeType
	NumPorts int
}

// TopologyPort is a graph vertex for a node port.
type TopologyPort struct {
	ID           string
	PortID       int64
	NodeID       int64
	NodeGUID     string
	PortGUID     string
	PortNum      int
	PortState    int
	PortPhyState int
}

// TopologyEdge is a directed graph connection.
type TopologyEdge struct {
	ID    int64
	LogID int64
	From  string
	To    string
	Type  EdgeType
}

// NodeTypeFromRaw converts the raw db_csv node type into a normalized NodeType.
func NodeTypeFromRaw(raw int) NodeType {
	switch raw {
	case 1:
		return NodeTypeHost
	case 2:
		return NodeTypeSwitch
	default:
		return NodeTypeUnknown
	}
}
