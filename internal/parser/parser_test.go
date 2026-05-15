package parser

import (
	"strings"
	"testing"

	"github.com/cldsty/log-parser/internal/domain"
)

func TestParseDBCSV(t *testing.T) {
	input := `START_NODES
NodeDesc,NumPorts,NodeType,ClassVersion,BaseVersion,SystemImageGUID,NodeGUID,PortGUID
"HOST_1",1,1,1,1,0xhost1,0xhost1,0xhost1
"SWITCH_1",65,2,1,1,0xswitch1,0xswitch1,0xswitch1
END_NODES

START_PORTS
NodeGuid,PortGuid,PortNum,MKey,GIDPrfx,MSMLID,LID,CapMsk,M_KeyLeasePeriod,DiagCode,LinkWidthActv,LinkWidthSup,LinkWidthEn,LocalPortNum,LinkSpeedEn,LinkSpeedActv,LMC,MKeyProtBits,LinkDownDefState,PortPhyState,PortState,LinkSpeedSup,VLArbHighCap,VLHighLimit,InitType,VLCap,MSMSL,NMTU,FilterRawOutb,FilterRawInb,PartEnfOutb,PartEnfInb,OpVLs,HoQLife,VLStallCnt,MTUCap,InitTypeReply,VLArbLowCap,PKeyViolations,MKeyViolations,SubnTmo,MulticastPKeyTrapSuppressionEnabled,ClientReregister,GUIDCap,QKeyViolations,MaxCreditHint,OverrunErrs,LocalPhyError,RespTimeValue,LinkRoundTripLatency,OOOSLMask,CapMsk2,FECActv,RetransActv
0xhost1,0xhost1,1,0xffffffffff,0xffffffffff,1,1,2807162954,60,0,2,19,19,1,3841,2048,0,0,2,5,4,3841,8,0,0,3,0,5,0,0,0,0,2,0,0,5,0,8,0,0,18,1,0,8,0,0,8,8,16,270,0xffff,1074,14,0
0xswitch1,0xswitch1,0,0xffffffffff,0xffffffffff,1,22,3847280712,60,0,0,0,0,1,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,18,0,0,1,0,0,0,0,19,0,N/A,1083,N/A,N/A
END_PORTS

START_SWITCHES
NodeGUID,LinearFDBCap,RandomFDBCap,MCastFDBCap,LinearFDBTop,DefPort,DefMCastPriPort,DefMCastNotPriPort,LifeTimeValue,PortStateChange,OptimizedSLVLMapping,LidsPerPort,PartEnfCap,InbEnfCap,OutbEnfCap,FilterRawInbCap,FilterRawOutbCap,ENP0,MCastFDBTop
0xswitch1,49152,0,8192,78,0,255,255,18,0,3,0,32,1,1,1,1,0,49183
END_SWITCHES

START_SYSTEM_GENERAL_INFORMATION
NodeGuid,SerialNumber,PartNumber,Revision,ProductName
0xswitch1,SOS123,MMM-MAV,AA,"Gorilla Prod"
END_SYSTEM_GENERAL_INFORMATION`

	parsed, err := ParseDBCSV(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseDBCSV returned error: %v", err)
	}

	if len(parsed.Nodes) != 2 {
		t.Fatalf("expected 2 nodes, got %d", len(parsed.Nodes))
	}
	if parsed.Nodes[0].Type != domain.NodeTypeHost {
		t.Fatalf("expected first node to be host, got %s", parsed.Nodes[0].Type)
	}
	if len(parsed.Ports) != 2 {
		t.Fatalf("expected 2 ports, got %d", len(parsed.Ports))
	}
	if parsed.Ports[1].RawAttributes["FECActv"] != "N/A" {
		t.Fatalf("expected raw attributes to keep N/A value")
	}
	if len(parsed.Switches) != 1 {
		t.Fatalf("expected 1 switch info, got %d", len(parsed.Switches))
	}
	if parsed.NodeInfos[0].ProductName != "Gorilla Prod" {
		t.Fatalf("expected quoted product name to be parsed, got %q", parsed.NodeInfos[0].ProductName)
	}
}

func TestParseDBCSVMissingRequiredSection(t *testing.T) {
	input := `START_NODES
NodeDesc,NumPorts,NodeType,ClassVersion,BaseVersion,SystemImageGUID,NodeGUID,PortGUID
"HOST_1",1,1,1,1,0xhost1,0xhost1,0xhost1
END_NODES`

	_, err := ParseDBCSV(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for missing required sections")
	}
}

func TestParseDBCSVRejectsUnclosedSection(t *testing.T) {
	input := `START_NODES
NodeDesc,NumPorts,NodeType,ClassVersion,BaseVersion,SystemImageGUID,NodeGUID,PortGUID
"HOST_1",1,1,1,1,0xhost1,0xhost1,0xhost1`

	_, err := ParseDBCSV(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for unclosed section")
	}
}

func TestParseDBCSVRejectsDuplicatedSection(t *testing.T) {
	input := `START_NODES
NodeDesc,NumPorts,NodeType,ClassVersion,BaseVersion,SystemImageGUID,NodeGUID,PortGUID
"HOST_1",1,1,1,1,0xhost1,0xhost1,0xhost1
END_NODES
START_NODES
NodeDesc,NumPorts,NodeType,ClassVersion,BaseVersion,SystemImageGUID,NodeGUID,PortGUID
"HOST_2",1,1,1,1,0xhost2,0xhost2,0xhost2
END_NODES`

	_, err := ParseDBCSV(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for duplicated section")
	}
}

func TestParseDBCSVRejectsWrongFieldCount(t *testing.T) {
	input := `START_NODES
NodeDesc,NumPorts,NodeType
"HOST_1",1
END_NODES`

	_, err := readSections(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for wrong field count")
	}
}

func TestParseDBCSVRejectsInvalidInteger(t *testing.T) {
	input := `START_NODES
NodeDesc,NumPorts,NodeType,ClassVersion,BaseVersion,SystemImageGUID,NodeGUID,PortGUID
"HOST_1",not-a-number,1,1,1,0xhost1,0xhost1,0xhost1
END_NODES

START_PORTS
NodeGuid,PortGuid,PortNum,MKey,GIDPrfx,MSMLID,LID,CapMsk,M_KeyLeasePeriod,DiagCode,LinkWidthActv,LinkWidthSup,LinkWidthEn,LocalPortNum,LinkSpeedEn,LinkSpeedActv,LMC,MKeyProtBits,LinkDownDefState,PortPhyState,PortState,LinkSpeedSup,VLArbHighCap,VLHighLimit,InitType,VLCap,MSMSL,NMTU,FilterRawOutb,FilterRawInb,PartEnfOutb,PartEnfInb,OpVLs,HoQLife,VLStallCnt,MTUCap,InitTypeReply,VLArbLowCap,PKeyViolations,MKeyViolations,SubnTmo,MulticastPKeyTrapSuppressionEnabled,ClientReregister,GUIDCap,QKeyViolations,MaxCreditHint,OverrunErrs,LocalPhyError,RespTimeValue,LinkRoundTripLatency,OOOSLMask,CapMsk2,FECActv,RetransActv
0xhost1,0xhost1,1,0xffffffffff,0xffffffffff,1,1,2807162954,60,0,2,19,19,1,3841,2048,0,0,2,5,4,3841,8,0,0,3,0,5,0,0,0,0,2,0,0,5,0,8,0,0,18,1,0,8,0,0,8,8,16,270,0xffff,1074,14,0
END_PORTS

START_SWITCHES
NodeGUID,LinearFDBCap,RandomFDBCap,MCastFDBCap,LinearFDBTop,DefPort,DefMCastPriPort,DefMCastNotPriPort,LifeTimeValue,PortStateChange,OptimizedSLVLMapping,LidsPerPort,PartEnfCap,InbEnfCap,OutbEnfCap,FilterRawInbCap,FilterRawOutbCap,ENP0,MCastFDBTop
0xhost1,49152,0,8192,78,0,255,255,18,0,3,0,32,1,1,1,1,0,49183
END_SWITCHES

START_SYSTEM_GENERAL_INFORMATION
NodeGuid,SerialNumber,PartNumber,Revision,ProductName
0xhost1,SOS123,MMM-MAV,AA,"Gorilla"
END_SYSTEM_GENERAL_INFORMATION`

	_, err := ParseDBCSV(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for invalid integer")
	}
}

func TestParseSharpInfo(t *testing.T) {
	input := `-------------------------------------------------------------------------------------------
SW_GUID=switch1
-------------------------------------------------------------------------------------------
endianness = 10
enable_endianness_per_job = 0
reproducibility_disable = 30
`

	infos, err := ParseSharpInfo(strings.NewReader(input))
	if err != nil {
		t.Fatalf("ParseSharpInfo returned error: %v", err)
	}
	if len(infos) != 1 {
		t.Fatalf("expected 1 sharp info, got %d", len(infos))
	}
	if infos[0].SwitchGUID != "switch1" {
		t.Fatalf("expected switch1, got %q", infos[0].SwitchGUID)
	}
	if infos[0].Endianness != 10 {
		t.Fatalf("expected endianness 10, got %d", infos[0].Endianness)
	}
}

func TestParseSharpInfoParameterBeforeSwitch(t *testing.T) {
	input := `endianness = 10`

	_, err := ParseSharpInfo(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for parameter before SW_GUID")
	}
}

func TestParseSharpInfoRequiresParameters(t *testing.T) {
	input := `SW_GUID=switch1
endianness = 10`

	_, err := ParseSharpInfo(strings.NewReader(input))
	if err == nil {
		t.Fatal("expected error for missing sharp_an_info parameters")
	}
}
