package service

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/biaggii/Proxy-Chains/go-wails3/internal/domain"
)

func TestImportAndExportSOCKSShareLinkRoundTrip(t *testing.T) {
	secrets := subscriptionSecrets{}
	store := &memoryStore{workspace: domain.DefaultWorkspace()}
	service, err := NewWorkspaceServiceWithDependencies(context.Background(), store, secrets, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	const input = "socks://" + "YmxxdGJsZ2Q6cmU0YjE1YzcycGNx" + "@138.226.89.144:7332#U1%20T2"
	imported, err := service.ImportShareLinks(input)
	if err != nil {
		t.Fatal(err)
	}
	if imported.Imported != 1 || len(imported.Workspace.Nodes) != 1 || len(imported.Errors) != 0 {
		t.Fatalf("unexpected import result: imported=%d nodes=%d errors=%v", imported.Imported, len(imported.Workspace.Nodes), imported.Errors)
	}
	node := imported.Workspace.Nodes[0]
	if node.Protocol != domain.ProtocolSOCKS5 || node.Name != "U1 T2" || node.Server != "138.226.89.144" || node.Port != 7332 {
		t.Fatalf("share link parsed incorrectly: %+v", node)
	}
	if got := secrets[node.Credentials.UsernameRef]; got != "blqtblgd" {
		t.Fatalf("username stored incorrectly: %q", got)
	}
	if got := secrets[node.Credentials.PasswordRef]; got != "re4b15c72pcq" {
		t.Fatalf("password stored incorrectly: %q", got)
	}
	exported, err := service.ExportShareLinks([]string{node.ID})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := url.Parse(exported)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Scheme != "socks" || parsed.Host != "138.226.89.144:7332" || parsed.Fragment != "U1 T2" {
		t.Fatalf("exported link has incorrect endpoint/name: %s", exported)
	}
	if strings.Contains(exported, "blqtblgd") || strings.Contains(exported, "re4b15c72pcq") {
		t.Fatal("SOCKS credentials should be base64 encoded in the exported URI")
	}
	secondStore := &memoryStore{workspace: domain.DefaultWorkspace()}
	second, err := NewWorkspaceServiceWithDependencies(context.Background(), secondStore, subscriptionSecrets{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	secondImport, err := second.ImportShareLinks(exported)
	if err != nil {
		t.Fatal(err)
	}
	if secondImport.Imported != 1 || secondImport.Workspace.Nodes[0].Server != node.Server || secondImport.Workspace.Nodes[0].Port != node.Port {
		t.Fatalf("exported link could not be imported again: %+v", secondImport)
	}
}

func TestImportShareLinksKeepsValidLinesAndReportsInvalidOnes(t *testing.T) {
	service, err := NewWorkspaceServiceWithDependencies(context.Background(), &memoryStore{workspace: domain.DefaultWorkspace()}, subscriptionSecrets{}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	result, err := service.ImportShareLinks("socks://127.0.0.1:1080#Local\nnot-a-share-link")
	if err != nil {
		t.Fatal(err)
	}
	if result.Imported != 1 || len(result.Errors) != 1 || len(result.Workspace.Nodes) != 1 {
		t.Fatalf("valid links should import while invalid lines are reported: %+v", result)
	}
}
