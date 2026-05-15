package parser

import (
	"bufio"
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/cldsty/log-parser/internal/domain"
)

const (
	sectionNodes             = "NODES"
	sectionPorts             = "PORTS"
	sectionSwitches          = "SWITCHES"
	sectionSystemInformation = "SYSTEM_GENERAL_INFORMATION"
)

// ParseDBCSVFile opens and parses an ibdiagnet2.db_csv file.
func ParseDBCSVFile(path string) (domain.ParsedLog, error) {
	file, err := os.Open(path)
	if err != nil {
		return domain.ParsedLog{}, fmt.Errorf("open db_csv file: %w", err)
	}
	defer file.Close()

	return ParseDBCSV(file)
}

// ParseDBCSV parses the sectioned db_csv format into a ParsedLog.
func ParseDBCSV(r io.Reader) (domain.ParsedLog, error) {
	sections, err := readSections(r)
	if err != nil {
		return domain.ParsedLog{}, err
	}

	for _, name := range []string{
		sectionNodes,
		sectionPorts,
		sectionSwitches,
		sectionSystemInformation,
	} {
		if _, ok := sections[name]; !ok {
			return domain.ParsedLog{}, invalidFormat("required section %s is missing", name)
		}
	}

	nodes, err := parseNodes(sections[sectionNodes])
	if err != nil {
		return domain.ParsedLog{}, err
	}

	ports, err := parsePorts(sections[sectionPorts])
	if err != nil {
		return domain.ParsedLog{}, err
	}

	switches, err := parseSwitches(sections[sectionSwitches])
	if err != nil {
		return domain.ParsedLog{}, err
	}

	nodeInfos, err := parseNodeInfos(sections[sectionSystemInformation])
	if err != nil {
		return domain.ParsedLog{}, err
	}

	return domain.ParsedLog{
		Nodes:     nodes,
		Ports:     ports,
		Switches:  switches,
		NodeInfos: nodeInfos,
	}, nil
}

func parseNodes(rows []map[string]string) ([]domain.Node, error) {
	nodes := make([]domain.Node, 0, len(rows))
	for i, row := range rows {
		rawType, err := requiredInt(row, "NodeType")
		if err != nil {
			return nil, rowError(sectionNodes, i, err)
		}

		numPorts, err := requiredInt(row, "NumPorts")
		if err != nil {
			return nil, rowError(sectionNodes, i, err)
		}

		classVersion, err := requiredInt(row, "ClassVersion")
		if err != nil {
			return nil, rowError(sectionNodes, i, err)
		}

		baseVersion, err := requiredInt(row, "BaseVersion")
		if err != nil {
			return nil, rowError(sectionNodes, i, err)
		}

		nodeGUID, err := requiredString(row, "NodeGUID")
		if err != nil {
			return nil, rowError(sectionNodes, i, err)
		}

		nodes = append(nodes, domain.Node{
			Description:     strings.Trim(row["NodeDesc"], `"`),
			NumPorts:        numPorts,
			Type:            domain.NodeTypeFromRaw(rawType),
			RawType:         rawType,
			ClassVersion:    classVersion,
			BaseVersion:     baseVersion,
			SystemImageGUID: row["SystemImageGUID"],
			NodeGUID:        nodeGUID,
			PortGUID:        row["PortGUID"],
		})
	}

	return nodes, nil
}

func parsePorts(rows []map[string]string) ([]domain.Port, error) {
	ports := make([]domain.Port, 0, len(rows))
	for i, row := range rows {
		nodeGUID, err := requiredString(row, "NodeGuid")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}

		portNum, err := requiredInt(row, "PortNum")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}

		lid, err := optionalInt(row, "LID")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}
		localPortNum, err := optionalInt(row, "LocalPortNum")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}
		portState, err := optionalInt(row, "PortState")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}
		portPhyState, err := optionalInt(row, "PortPhyState")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}
		linkWidthActive, err := optionalInt(row, "LinkWidthActv")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}
		linkWidthSupported, err := optionalInt(row, "LinkWidthSup")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}
		linkWidthEnabled, err := optionalInt(row, "LinkWidthEn")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}
		linkSpeedActive, err := optionalInt(row, "LinkSpeedActv")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}
		linkSpeedSupported, err := optionalInt(row, "LinkSpeedSup")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}
		linkSpeedEnabled, err := optionalInt(row, "LinkSpeedEn")
		if err != nil {
			return nil, rowError(sectionPorts, i, err)
		}

		ports = append(ports, domain.Port{
			NodeGUID:           nodeGUID,
			PortGUID:           row["PortGuid"],
			PortNum:            portNum,
			LID:                lid,
			LocalPortNum:       localPortNum,
			PortState:          portState,
			PortPhyState:       portPhyState,
			LinkWidthActive:    linkWidthActive,
			LinkWidthSupported: linkWidthSupported,
			LinkWidthEnabled:   linkWidthEnabled,
			LinkSpeedActive:    linkSpeedActive,
			LinkSpeedSupported: linkSpeedSupported,
			LinkSpeedEnabled:   linkSpeedEnabled,
			RawAttributes:      cloneMap(row),
		})
	}

	return ports, nil
}

func parseSwitches(rows []map[string]string) ([]domain.SwitchInfo, error) {
	switches := make([]domain.SwitchInfo, 0, len(rows))
	for i, row := range rows {
		nodeGUID, err := requiredString(row, "NodeGUID")
		if err != nil {
			return nil, rowError(sectionSwitches, i, err)
		}

		linearFDBCap, err := optionalInt(row, "LinearFDBCap")
		if err != nil {
			return nil, rowError(sectionSwitches, i, err)
		}
		randomFDBCap, err := optionalInt(row, "RandomFDBCap")
		if err != nil {
			return nil, rowError(sectionSwitches, i, err)
		}
		mcastFDBCap, err := optionalInt(row, "MCastFDBCap")
		if err != nil {
			return nil, rowError(sectionSwitches, i, err)
		}
		linearFDBTop, err := optionalInt(row, "LinearFDBTop")
		if err != nil {
			return nil, rowError(sectionSwitches, i, err)
		}
		mcastFDBTop, err := optionalInt(row, "MCastFDBTop")
		if err != nil {
			return nil, rowError(sectionSwitches, i, err)
		}

		switches = append(switches, domain.SwitchInfo{
			NodeGUID:      nodeGUID,
			LinearFDBCap:  linearFDBCap,
			RandomFDBCap:  randomFDBCap,
			MCastFDBCap:   mcastFDBCap,
			LinearFDBTop:  linearFDBTop,
			MCastFDBTop:   mcastFDBTop,
			RawAttributes: cloneMap(row),
		})
	}

	return switches, nil
}

func parseNodeInfos(rows []map[string]string) ([]domain.NodeInfo, error) {
	infos := make([]domain.NodeInfo, 0, len(rows))
	for i, row := range rows {
		nodeGUID, err := requiredString(row, "NodeGuid")
		if err != nil {
			return nil, rowError(sectionSystemInformation, i, err)
		}

		infos = append(infos, domain.NodeInfo{
			NodeGUID:     nodeGUID,
			SerialNumber: row["SerialNumber"],
			PartNumber:   row["PartNumber"],
			Revision:     row["Revision"],
			ProductName:  row["ProductName"],
		})
	}

	return infos, nil
}

// readSections splits START_/END_ blocks into CSV row maps.
func readSections(r io.Reader) (map[string][]map[string]string, error) {
	scanner := bufio.NewScanner(r)
	sections := make(map[string][]map[string]string)
	var currentSection string
	var currentLines []string
	lineNumber := 0

	for scanner.Scan() {
		lineNumber++
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}

		if strings.HasPrefix(line, "START_") {
			if currentSection != "" {
				return nil, invalidFormat("section %s was not closed before %s", currentSection, line)
			}

			currentSection = strings.TrimPrefix(line, "START_")
			currentLines = currentLines[:0]
			continue
		}

		if strings.HasPrefix(line, "END_") {
			if currentSection == "" {
				return nil, invalidFormat("unexpected %s without started section", line)
			}

			closedSection := strings.TrimPrefix(line, "END_")
			if closedSection != currentSection {
				return nil, invalidFormat("section %s closed by END_%s", currentSection, closedSection)
			}

			rows, err := parseCSVSection(currentSection, currentLines)
			if err != nil {
				return nil, err
			}
			if _, exists := sections[currentSection]; exists {
				return nil, invalidFormat("section %s is duplicated", currentSection)
			}
			sections[currentSection] = rows
			currentSection = ""
			continue
		}

		if currentSection == "" {
			return nil, invalidFormat("line %d outside section: %s", lineNumber, line)
		}
		currentLines = append(currentLines, line)
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("read db_csv: %w", err)
	}
	if currentSection != "" {
		return nil, invalidFormat("section %s was not closed", currentSection)
	}

	return sections, nil
}

func parseCSVSection(section string, lines []string) ([]map[string]string, error) {
	if len(lines) == 0 {
		return nil, invalidFormat("section %s is empty", section)
	}

	reader := csv.NewReader(strings.NewReader(strings.Join(lines, "\n")))
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header for section %s: %w", section, err)
	}
	if len(header) == 0 {
		return nil, invalidFormat("section %s has empty header", section)
	}

	rows := make([]map[string]string, 0, len(lines)-1)
	lineNumber := 1
	for {
		lineNumber++
		record, err := reader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("read row %d in section %s: %w", lineNumber, section, err)
		}
		if len(record) != len(header) {
			return nil, invalidFormat(
				"row %d in section %s has %d fields, expected %d",
				lineNumber,
				section,
				len(record),
				len(header),
			)
		}

		row := make(map[string]string, len(header))
		for i, name := range header {
			row[name] = record[i]
		}
		rows = append(rows, row)
	}

	return rows, nil
}
