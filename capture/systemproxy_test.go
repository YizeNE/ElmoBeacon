package capture

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/windows/registry"
)

func readProxySnapshot(t *testing.T) ProxyState {
	t.Helper()
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.QUERY_VALUE)
	if err != nil {
		t.Fatalf("open internet settings: %v", err)
	}
	defer key.Close()

	state := ProxyState{}
	if v, _, err := key.GetIntegerValue("ProxyEnable"); err == nil {
		state.ProxyEnable = proxyValue{Existed: true, Value: fmt.Sprintf("%d", v)}
	}
	if v, _, err := key.GetStringValue("ProxyServer"); err == nil {
		state.ProxyServer = proxyValue{Existed: true, Value: v}
	}
	if v, _, err := key.GetStringValue("ProxyOverride"); err == nil {
		state.ProxyOverride = proxyValue{Existed: true, Value: v}
	}
	return state
}

// TestSystemProxySaveRestore 验证抓包期间覆盖系统代理、结束后完整恢复。
func TestSystemProxySaveRestore(t *testing.T) {
	statePath := filepath.Join(t.TempDir(), ProxyStateFile)
	before := readProxySnapshot(t)

	// 即使断言失败也确保恢复原始配置
	defer func() {
		if err := Restore(statePath); err != nil {
			t.Errorf("deferred restore: %v", err)
		}
	}()

	if err := SaveAndEnable(statePath, 12345); err != nil {
		t.Fatalf("save and enable: %v", err)
	}
	enabled := readProxySnapshot(t)
	if !enabled.ProxyEnable.Existed || enabled.ProxyEnable.Value != "1" {
		t.Errorf("proxy not enabled: %+v", enabled.ProxyEnable)
	}
	if enabled.ProxyServer.Value != "127.0.0.1:12345" {
		t.Errorf("proxy server = %q", enabled.ProxyServer.Value)
	}
	if _, err := filepath.Abs(statePath); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(statePath); err != nil {
		t.Fatalf("state file missing: %v", err)
	}

	if err := Restore(statePath); err != nil {
		t.Fatalf("restore: %v", err)
	}
	after := readProxySnapshot(t)
	if after.ProxyEnable != before.ProxyEnable {
		t.Errorf("ProxyEnable not restored: before=%+v after=%+v", before.ProxyEnable, after.ProxyEnable)
	}
	if after.ProxyServer != before.ProxyServer {
		t.Errorf("ProxyServer not restored: before=%+v after=%+v", before.ProxyServer, after.ProxyServer)
	}
	if after.ProxyOverride != before.ProxyOverride {
		t.Errorf("ProxyOverride not restored: before=%+v after=%+v", before.ProxyOverride, after.ProxyOverride)
	}
	if _, err := os.Stat(statePath); !os.IsNotExist(err) {
		t.Errorf("state file should be removed after restore, err=%v", err)
	}

	// 幂等：再次恢复不应报错
	if err := Restore(statePath); err != nil {
		t.Errorf("second restore should be a no-op: %v", err)
	}
}

func TestContainsSubjectEncodings(t *testing.T) {
	plain := []byte("some prefix ElmoBeacon Capture CA suffix")
	if !containsSubject(plain, caCommonName) {
		t.Error("plain ascii match failed")
	}

	utf16 := []byte("prefix\x00")
	for i := 0; i < len(caCommonName); i++ {
		utf16 = append(utf16, caCommonName[i], 0)
	}
	utf16 = append(utf16, 0, 0)
	if !containsSubject(utf16, caCommonName) {
		t.Error("utf-16le match failed")
	}

	if containsSubject([]byte("nothing here"), caCommonName) {
		t.Error("false positive")
	}
}
