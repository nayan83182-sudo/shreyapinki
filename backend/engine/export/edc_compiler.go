package export

import (
"archetype-backend/engine/models"
"encoding/json"
"encoding/xml"
"fmt"
"strings"
"time"
)

type EDCCompiler struct{}

func NewEDCCompiler() *EDCCompiler {
return &EDCCompiler{}
}

type ExportFormat string

const (
CDISC_ODM     ExportFormat = "CDISC-ODM"
Medidata_RAVE ExportFormat = "Medidata-RAVE"
OpenClinica   ExportFormat = "OpenClinica"
RedCap        ExportFormat = "REDCap"
Infer         ExportFormat = "Infer"
)

type EDCExportResult struct {
Format       ExportFormat `json:"format"`
Content      string       `json:"content"`
FileName     string       `json:"file_name"`
GeneratedAt  time.Time    `json:"generated_at"`
ProtocolID   string       `json:"protocol_id"`
ProtocolName string       `json:"protocol_name"`
Version      string       `json:"version"`
}

func (ec *EDCCompiler) CompileToEDC(protocol *models.Protocol, format ExportFormat) (*EDCExportResult, error) {
result := &EDCExportResult{
Format:       format,
GeneratedAt:  time.Now(),
ProtocolID:   protocol.ID,
ProtocolName: protocol.Name,
Version:      protocol.Version,
}

var err error
switch format {
case CDISC_ODM:
result.Content, err = ec.compileToCDISCODM(protocol)
result.FileName = fmt.Sprintf("%s_cdisc_odm.xml", protocol.ID)
case Medidata_RAVE:
result.Content, err = ec.compileToMedidata(protocol)
result.FileName = fmt.Sprintf("%s_medidata.xml", protocol.ID)
case OpenClinica:
result.Content, err = ec.compileToOpenClinica(protocol)
result.FileName = fmt.Sprintf("%s_openclinica.xml", protocol.ID)
case RedCap:
result.Content, err = ec.compileToRedCap(protocol)
result.FileName = fmt.Sprintf("%s_redcap.csv", protocol.ID)
case Infer:
result.Content, err = ec.compileToInfer(protocol)
result.FileName = fmt.Sprintf("%s_infer.json", protocol.ID)
default:
return nil, fmt.Errorf("unsupported export format: %s", format)
}

if err != nil {
return nil, err
}

return result, nil
}

type odmStudy struct {
OID  string `xml:"OID,attr"`
Name string `xml:"GlobalVariables>StudyName"`
}

type ODM struct {
XMLName  xml.Name   `xml:"ODM"`
FileOID  string     `xml:"FileOID,attr"`
FileType string     `xml:"FileType,attr"`
Studies  []odmStudy `xml:"Study"`
}

func (ec *EDCCompiler) compileToCDISCODM(protocol *models.Protocol) (string, error) {
odm := ODM{
FileOID:  protocol.ID,
FileType: "Snapshot",
Studies: []odmStudy{
{OID: protocol.ID, Name: protocol.Name},
},
}
output, err := xml.MarshalIndent(odm, "", "  ")
if err != nil {
return "", err
}
return `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + string(output), nil
}

type mdStudy struct {
XMLName xml.Name `xml:"Study"`
Name    string   `xml:"Name,attr"`
Version string   `xml:"Version,attr"`
}

func (ec *EDCCompiler) compileToMedidata(protocol *models.Protocol) (string, error) {
md := mdStudy{Name: protocol.Name, Version: protocol.Version}
output, err := xml.MarshalIndent(md, "", "  ")
if err != nil {
return "", err
}
return `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + string(output), nil
}

type ocStudy struct {
XMLName xml.Name `xml:"Study"`
OID     string   `xml:"OID,attr"`
Name    string   `xml:"Name,attr"`
}

func (ec *EDCCompiler) compileToOpenClinica(protocol *models.Protocol) (string, error) {
os := ocStudy{OID: protocol.ID, Name: protocol.Name}
output, err := xml.MarshalIndent(os, "", "  ")
if err != nil {
return "", err
}
return `<?xml version="1.0" encoding="UTF-8"?>` + "\n" + string(output), nil
}

func (ec *EDCCompiler) compileToRedCap(protocol *models.Protocol) (string, error) {
var sb strings.Builder
sb.WriteString("Variable / Field Name,Form Name,Field Type,Field Label\n")
for _, a := range protocol.Assessments {
ft := "text"
if a.Category == "lab" || a.Category == "vitals" {
ft = "number"
}
fmt.Fprintf(&sb, "%s,assessments,%s,%s\n", a.ID, ft, a.Name)
}
return sb.String(), nil
}

type iv struct {
VisitID   string `json:"visit_id"`
VisitName string `json:"visit_name"`
Day       int    `json:"day"`
}

type infStudy struct {
StudyID   string `json:"study_id"`
StudyName string `json:"study_name"`
Version   string `json:"version"`
Visits    []iv   `json:"visits"`
}

func (ec *EDCCompiler) compileToInfer(protocol *models.Protocol) (string, error) {
visits := []iv{}
for _, v := range protocol.Visits {
visits = append(visits, iv{VisitID: v.ID, VisitName: v.Name, Day: v.Day})
}
s := infStudy{StudyID: protocol.ID, StudyName: protocol.Name, Version: protocol.Version, Visits: visits}
output, err := json.MarshalIndent(s, "", "  ")
if err != nil {
return "", err
}
return string(output), nil
}
