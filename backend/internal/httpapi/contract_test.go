package httpapi

import (
	"bytes"
	"encoding/json"
	"os"
	"reflect"
	"testing"

	"github.com/zed123-hub/simpleops-knowledge/internal/kbmcp"
	"github.com/zed123-hub/simpleops-knowledge/internal/rag"
)

// contractFile 是和 SimpleOps Agent 共用的接口样例（两个仓库各放一份一模一样的，见 contract/README.md）。
const contractFile = "../../../contract/knowledge-api.json"

func loadContract(t *testing.T) map[string]json.RawMessage {
	t.Helper()
	raw, err := os.ReadFile(contractFile)
	if err != nil {
		t.Fatal(err)
	}
	var fx map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fx); err != nil {
		t.Fatalf("%s 不是合法的 JSON：%v", contractFile, err)
	}
	return fx
}

// decodeStrict 把样例解析进平台的结构：样例里有平台不认识的字段就报错。
func decodeStrict(t *testing.T, name string, raw json.RawMessage, out any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(out); err != nil {
		t.Fatalf("%s：平台的结构解析不了样例（字段名或类型对不上）：%v", name, err)
	}
}

// sameJSON 比较两段 JSON 的内容（不管键的顺序和空白）。
func sameJSON(t *testing.T, a, b []byte) bool {
	t.Helper()
	var x, y any
	if err := json.Unmarshal(a, &x); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &y); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(x, y)
}

// TestContractResponses：平台的回答和样例一模一样——样例里的字段平台都认识，平台回答里的字段样例里都有。
// 失败说明改了回答的格式：先改 contract/knowledge-api.json，再同步到 simpleops-agent 仓库并让那边的测试通过。
func TestContractResponses(t *testing.T) {
	fx := loadContract(t)
	responses := map[string]func() any{
		"info":              func() any { return new(kbInfo) },
		"mcp_search_output": func() any { return new(kbmcp.SearchOutput) },
		"mcp_fetch_output":  func() any { return new(kbmcp.FetchOutput) },
		"document":          func() any { return new(rag.DocumentView) },
		"documents": func() any {
			return new(struct {
				Documents []rag.DocumentSummary `json:"documents"`
			})
		},
		"versions": func() any {
			return new(struct {
				Versions []rag.Version `json:"versions"`
			})
		},
		"folders": func() any {
			return new(struct {
				Folders []rag.Folder `json:"folders"`
			})
		},
		"folder":                  func() any { return new(rag.Folder) },
		"save_result":             func() any { return new(rag.SaveResult) },
		"incident_draft_response": func() any { return new(incidentDraftResponse) },
		"error": func() any {
			return new(struct {
				Error string `json:"error"`
			})
		},
		"sensitive_error": func() any {
			return new(struct {
				Error     string        `json:"error"`
				Sensitive []rag.Finding `json:"sensitive"`
			})
		},
	}
	for name, newOut := range responses {
		raw, ok := fx[name]
		if !ok {
			t.Errorf("样例里没有 %s", name)
			continue
		}
		out := newOut()
		decodeStrict(t, name, raw, out)
		again, err := json.Marshal(out)
		if err != nil {
			t.Fatal(err)
		}
		if !sameJSON(t, raw, again) {
			t.Errorf("%s：平台回答的格式和样例不一样（样例少了字段，或者 omitempty 的字段在样例里是空值）\n样例：%s\n平台：%s", name, raw, again)
		}
	}
}

// TestContractRequests：Agent 发来的请求里，每个字段平台都认识（不会被悄悄忽略）。
func TestContractRequests(t *testing.T) {
	fx := loadContract(t)
	requests := map[string]any{
		"mcp_search_input":        new(kbmcp.SearchInput),
		"mcp_fetch_input":         new(kbmcp.FetchInput),
		"create_document_request": new(integrationDocumentRequest),
		"save_content_request":    new(contentRequest),
		"create_folder_request":   new(kbFolderRequest),
		"rename_folder_request":   new(kbFolderRequest),
		"incident_draft_request":  new(incidentDraftRequest),
	}
	for name, out := range requests {
		raw, ok := fx[name]
		if !ok {
			t.Errorf("样例里没有 %s", name)
			continue
		}
		decodeStrict(t, name, raw, out)
	}
}

// TestContractErrorMessages：Agent 按错误原文认出是哪种错，原文改了要同步改样例。
func TestContractErrorMessages(t *testing.T) {
	fx := loadContract(t)
	var msgs map[string]string
	if err := json.Unmarshal(fx["error_messages"], &msgs); err != nil {
		t.Fatal(err)
	}
	want := map[string]error{
		"name_taken":         rag.ErrNameTaken,
		"folder_not_found":   rag.ErrFolderNotFound,
		"document_not_found": rag.ErrDocumentNotFound,
		"version_not_found":  rag.ErrVersionNotFound,
		"no_file":            rag.ErrNoFile,
	}
	if len(msgs) != len(want) {
		t.Errorf("error_messages 应该正好有 %d 条，样例里有 %d 条", len(want), len(msgs))
	}
	for key, err := range want {
		if msgs[key] != err.Error() {
			t.Errorf("error_messages.%s：样例是 %q，平台是 %q", key, msgs[key], err.Error())
		}
	}
	var se struct {
		Error string `json:"error"`
	}
	json.Unmarshal(fx["sensitive_error"], &se)
	if se.Error != (&rag.SensitiveError{}).Error() {
		t.Errorf("sensitive_error.error：样例是 %q，平台是 %q", se.Error, (&rag.SensitiveError{}).Error())
	}
}
