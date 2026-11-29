package service

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/biaggii/Proxy-Chains/go-wails3/internal/domain"
	"github.com/biaggii/Proxy-Chains/go-wails3/internal/parser"
	"github.com/biaggii/Proxy-Chains/go-wails3/internal/security"
)

type ShareLinkImportResult struct {
	Workspace domain.Workspace `json:"workspace"`
	Imported  int              `json:"imported"`
	Errors    []string         `json:"errors"`
}

// ImportShareLinks imports one or more standard proxy share links into the
// active workspace. Credentials and protocol metadata remain in the OS vault.
func (s *WorkspaceService) ImportShareLinks(text string) (ShareLinkImportResult, error) {
	result := ShareLinkImportResult{Errors: []string{}}
	if strings.TrimSpace(text) == "" {
		return result, errors.New("clipboard does not contain any share links")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.secrets == nil || !s.secrets.Available() {
		return result, security.ErrUnavailable
	}
	nodes, parseErrors := parser.ParseShareLinks(context.Background(), text, "", s.secrets)
	for _, parseErr := range parseErrors {
		result.Errors = append(result.Errors, parseErr.Error())
	}
	if len(nodes) == 0 {
		return result, fmt.Errorf("no valid share links found: %s", strings.Join(result.Errors, "; "))
	}
	candidate := cloneWorkspace(s.state)
	candidate.Nodes = append(candidate.Nodes, nodes...)
	workspace, err := s.commit(candidate)
	if err != nil {
		for _, node := range nodes {
			for _, ref := range []string{node.Credentials.UsernameRef, node.Credentials.PasswordRef, node.Credentials.UUIDRef, node.Credentials.PrivateKeyRef, node.SourceMetadataRef} {
				if ref != "" {
					_ = s.secrets.Delete(context.Background(), ref)
				}
			}
		}
		return result, err
	}
	result.Workspace = workspace
	result.Imported = len(nodes)
	return result, nil
}

// ExportShareLinks returns v2rayN-compatible URI share links for selected nodes.
func (s *WorkspaceService) ExportShareLinks(nodeIDs []string) (string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(nodeIDs) == 0 {
		return "", errors.New("select at least one Base Node to export")
	}
	byID := make(map[string]domain.Node, len(s.state.Nodes))
	for _, node := range s.state.Nodes {
		byID[node.ID] = node
	}
	links := make([]string, 0, len(nodeIDs))
	for _, id := range nodeIDs {
		node, ok := byID[id]
		if !ok {
			return "", fmt.Errorf("Base Node %q does not exist", id)
		}
		link, err := s.exportNodeShareLink(node)
		if err != nil {
			return "", fmt.Errorf("export %q: %w", node.Name, err)
		}
		links = append(links, link)
	}
	return strings.Join(links, "\n"), nil
}

func (s *WorkspaceService) exportNodeShareLink(node domain.Node) (string, error) {
	get := func(ref string) (string, error) {
		if ref == "" {
			return "", nil
		}
		if s.secrets == nil || !s.secrets.Available() {
			return "", security.ErrUnavailable
		}
		return s.secrets.Get(context.Background(), ref)
	}
	username, err := get(node.Credentials.UsernameRef)
	if err != nil {
		return "", err
	}
	password, err := get(node.Credentials.PasswordRef)
	if err != nil {
		return "", err
	}
	uuid, err := get(node.Credentials.UUIDRef)
	if err != nil {
		return "", err
	}
	if node.SourceMetadataRef != "" {
		encoded, metadataErr := get(node.SourceMetadataRef)
		if metadataErr != nil {
			return "", metadataErr
		}
		metadataJSON, decodeErr := security.DecodeMetadataJSON(encoded)
		if decodeErr != nil {
			return "", fmt.Errorf("decode protocol metadata: %w", decodeErr)
		}
		var metadata struct {
			Extra map[string]any `json:"extra"`
		}
		if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
			return "", fmt.Errorf("read protocol metadata: %w", err)
		}
		if node.Protocol == domain.ProtocolShadowsocks {
			return exportShadowsocks(node, password, metadata.Extra)
		}
		if node.Protocol == domain.ProtocolVMess {
			return exportVMess(node, uuid, metadata.Extra)
		}
	}
	switch node.Protocol {
	case domain.ProtocolSOCKS5:
		return exportSOCKS(node, username, password)
	case domain.ProtocolHTTP:
		scheme := "http"
		if node.TLS.Enabled {
			scheme = "https"
		}
		return exportURLNode(scheme, node, username, password, "")
	case domain.ProtocolVLESS:
		return exportURLNode("vless", node, uuid, "", "vless")
	case domain.ProtocolTrojan:
		return exportURLNode("trojan", node, password, "", "trojan")
	case domain.ProtocolShadowsocks:
		return exportShadowsocks(node, password, nil)
	case domain.ProtocolVMess:
		return exportVMess(node, uuid, nil)
	default:
		return "", fmt.Errorf("share-link export is not supported for %s nodes", node.Protocol)
	}
}

func exportSOCKS(node domain.Node, username, password string) (string, error) {
	if node.Server == "" || node.Port == 0 {
		return "", errors.New("node has no valid server address")
	}
	u := &url.URL{Scheme: "socks", Host: netJoinHostPort(node.Server, node.Port), Fragment: node.Name}
	if username != "" || password != "" {
		encoded := base64.RawStdEncoding.EncodeToString([]byte(username + ":" + password))
		u.User = url.User(encoded)
	}
	return u.String(), nil
}

func exportURLNode(scheme string, node domain.Node, user, pass, protocol string) (string, error) {
	if node.Server == "" || node.Port == 0 {
		return "", errors.New("node has no valid server address")
	}
	u := &url.URL{Scheme: scheme, Host: netJoinHostPort(node.Server, node.Port), Fragment: node.Name}
	if user != "" || pass != "" {
		u.User = url.UserPassword(user, pass)
	}
	if protocol != "" {
		query := url.Values{}
		if node.Transport.Network != "" && node.Transport.Network != "tcp" {
			query.Set("type", node.Transport.Network)
		}
		if node.Transport.Host != "" {
			query.Set("host", node.Transport.Host)
		}
		if node.Transport.Path != "" {
			query.Set("path", node.Transport.Path)
		}
		if node.TLS.Enabled {
			if protocol == "vless" && node.Security != "" {
				query.Set("security", node.Security)
			} else {
				query.Set("security", "tls")
			}
		}
		if node.TLS.SNI != "" {
			query.Set("sni", node.TLS.SNI)
		}
		if len(node.TLS.ALPN) > 0 {
			query.Set("alpn", strings.Join(node.TLS.ALPN, ","))
		}
		if node.Flow != "" {
			query.Set("flow", node.Flow)
		}
		if node.TLS.Insecure {
			query.Set("allowInsecure", "1")
		}
		u.RawQuery = query.Encode()
	}
	return u.String(), nil
}

func exportShadowsocks(node domain.Node, password string, extra map[string]any) (string, error) {
	if node.Cipher == "" || password == "" {
		return "", errors.New("Shadowsocks node is missing cipher or password")
	}
	credentials := base64.RawURLEncoding.EncodeToString([]byte(node.Cipher + ":" + password))
	u := &url.URL{Scheme: "ss", Host: netJoinHostPort(node.Server, node.Port), User: url.User(credentials), Fragment: node.Name}
	if plugin, ok := extra["plugin"].(string); ok && plugin != "" {
		query := url.Values{}
		query.Set("plugin", plugin)
		if options, ok := extra["plugin_opts"].(map[string]any); ok {
			parts := []string{plugin}
			for key, value := range options {
				parts = append(parts, key+"="+fmt.Sprint(value))
			}
			query.Set("plugin", strings.Join(parts, ";"))
		}
		u.RawQuery = query.Encode()
	}
	return u.String(), nil
}

func exportVMess(node domain.Node, uuid string, extra map[string]any) (string, error) {
	if uuid == "" {
		return "", errors.New("VMess node is missing UUID")
	}
	value := map[string]any{"v": "2", "ps": node.Name, "add": node.Server, "port": strconv.Itoa(int(node.Port)), "id": uuid, "aid": node.AlterID, "scy": node.Security, "net": node.Transport.Network, "host": node.Transport.Host, "path": node.Transport.Path}
	if node.TLS.Enabled {
		value["tls"] = "tls"
		value["sni"] = node.TLS.SNI
	}
	if raw, ok := extra["vmess"].(map[string]any); ok {
		for key, item := range raw {
			if _, exists := value[key]; !exists {
				value[key] = item
			}
		}
	}
	data, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	return "vmess://" + base64.StdEncoding.EncodeToString(data), nil
}

func netJoinHostPort(host string, port uint16) string {
	return net.JoinHostPort(host, strconv.Itoa(int(port)))
}
