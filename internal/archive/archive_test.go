package archive

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"
)

const validDBCSV = `START_NODES
NodeDesc,NumPorts,NodeType,ClassVersion,BaseVersion,SystemImageGUID,NodeGUID,PortGUID
"HOST_1",1,1,1,1,0xhost1,0xhost1,0xhost1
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

const validSharpInfo = `-------------------------------------------------------------------------------------------
SW_GUID=switch1
-------------------------------------------------------------------------------------------
endianness = 10
enable_endianness_per_job = 0
reproducibility_disable = 30
`

func TestParseArchive(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.Mkdir(dataDir, 0o755); err != nil {
		t.Fatalf("create data dir: %v", err)
	}

	archivePath := filepath.Join(dataDir, "sample.zip")
	writeZip(t, archivePath, map[string]string{
		RequiredDBCSVInArchive:     validDBCSV,
		RequiredSharpInfoInArchive: validSharpInfo,
	})

	extractor := NewExtractor(dataDir)
	parsed, err := extractor.ParseArchive(archivePath)
	if err != nil {
		t.Fatalf("ParseArchive returned error: %v", err)
	}

	if len(parsed.Nodes) != 1 {
		t.Fatalf("expected 1 node, got %d", len(parsed.Nodes))
	}
	if len(parsed.Ports) != 1 {
		t.Fatalf("expected 1 port, got %d", len(parsed.Ports))
	}
	if len(parsed.SharpInfos) != 1 {
		t.Fatalf("expected 1 sharp info, got %d", len(parsed.SharpInfos))
	}
}

func TestExtractRejectsArchiveOutsideDataDir(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.Mkdir(dataDir, 0o755); err != nil {
		t.Fatalf("create data dir: %v", err)
	}

	outsideArchive := filepath.Join(root, "outside.zip")
	writeZip(t, outsideArchive, map[string]string{
		RequiredDBCSVInArchive:     validDBCSV,
		RequiredSharpInfoInArchive: validSharpInfo,
	})

	extractor := NewExtractor(dataDir)
	if _, err := extractor.Extract(outsideArchive); err == nil {
		t.Fatal("expected error for archive outside data dir")
	}
}

func TestExtractRequiresSharpInfo(t *testing.T) {
	root := t.TempDir()
	dataDir := filepath.Join(root, "data")
	if err := os.Mkdir(dataDir, 0o755); err != nil {
		t.Fatalf("create data dir: %v", err)
	}

	archivePath := filepath.Join(dataDir, "sample.zip")
	writeZip(t, archivePath, map[string]string{
		RequiredDBCSVInArchive: validDBCSV,
	})

	extractor := NewExtractor(dataDir)
	if _, err := extractor.Extract(archivePath); err == nil {
		t.Fatal("expected error for missing sharp_an_info")
	}
}

func writeZip(t *testing.T, path string, files map[string]string) {
	t.Helper()

	target, err := os.Create(path)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	defer target.Close()

	writer := zip.NewWriter(target)
	defer writer.Close()

	for name, content := range files {
		file, err := writer.Create(name)
		if err != nil {
			t.Fatalf("create zip entry %s: %v", name, err)
		}
		if _, err := file.Write([]byte(content)); err != nil {
			t.Fatalf("write zip entry %s: %v", name, err)
		}
	}
}
