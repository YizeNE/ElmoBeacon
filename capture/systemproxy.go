package capture

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"syscall"
	"time"

	"github.com/pkg/errors"
	"golang.org/x/sys/windows/registry"
)

const (
	// ProxyStateFile 是系统代理原始配置的标记文件名。
	ProxyStateFile   = "proxy-state.json"
	internetSettings = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`
)

var proxyMu sync.Mutex

type proxyValue struct {
	Existed bool   `json:"existed"`
	Value   string `json:"value,omitempty"`
}

// ProxyState 保存被覆盖前的系统代理配置，用于恢复；同时作为“代理已被本程序修改”的标记文件。
type ProxyState struct {
	ProxyEnable   proxyValue `json:"proxyEnable"`
	ProxyServer   proxyValue `json:"proxyServer"`
	ProxyOverride proxyValue `json:"proxyOverride"`
}

// SaveAndEnable 先把当前系统代理配置持久化为标记文件，再把系统代理指向本地抓包端口。
func SaveAndEnable(statePath string, port int) error {
	proxyMu.Lock()
	defer proxyMu.Unlock()

	// 若上次异常退出留下了旧标记，先恢复原始配置，避免原始值被覆盖丢失
	if _, err := os.Stat(statePath); err == nil {
		if err := restoreLocked(statePath); err != nil {
			return errors.Wrap(err, "failed to restore stale proxy state")
		}
	}

	current, err := readCurrentLocked()
	if err != nil {
		return errors.Wrap(err, "failed to read system proxy")
	}
	data, err := json.Marshal(current)
	if err != nil {
		return errors.Wrap(err, "failed to marshal proxy state")
	}
	if err := os.WriteFile(statePath, data, 0o644); err != nil {
		return errors.Wrap(err, "failed to write proxy state file")
	}

	if err := writeProxyServer(fmt.Sprintf("127.0.0.1:%d", port)); err != nil {
		os.Remove(statePath)
		return errors.Wrap(err, "failed to set system proxy server")
	}
	if err := writeProxyEnable("1"); err != nil {
		restoreLocked(statePath)
		return errors.Wrap(err, "failed to enable system proxy")
	}
	notifyInternetSettings()
	return nil
}

// Restore 恢复标记文件中记录的原始系统代理配置并删除标记文件。
// 没有标记文件时为幂等空操作。
func Restore(statePath string) error {
	proxyMu.Lock()
	defer proxyMu.Unlock()
	return restoreLocked(statePath)
}

func restoreLocked(statePath string) error {
	data, err := os.ReadFile(statePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return errors.Wrap(err, "failed to read proxy state file")
	}
	var state ProxyState
	if err := json.Unmarshal(data, &state); err != nil {
		return errors.Wrap(err, "failed to parse proxy state file")
	}

	if err := restoreValue("ProxyEnable", state.ProxyEnable, writeProxyEnable, deleteValue); err != nil {
		return err
	}
	if err := restoreValue("ProxyServer", state.ProxyServer, writeProxyServer, deleteValue); err != nil {
		return err
	}
	if err := restoreValue("ProxyOverride", state.ProxyOverride, writeProxyOverride, deleteValue); err != nil {
		return err
	}
	notifyInternetSettings()

	if err := os.Remove(statePath); err != nil && !os.IsNotExist(err) {
		return errors.Wrap(err, "failed to remove proxy state file")
	}
	return nil
}

func restoreValue(name string, saved proxyValue, write func(string) error, delete func(string) error) error {
	if saved.Existed {
		return write(saved.Value)
	}
	return delete(name)
}

func readCurrentLocked() (*ProxyState, error) {
	key, err := registry.OpenKey(registry.CURRENT_USER, internetSettings, registry.QUERY_VALUE)
	if err != nil {
		return nil, err
	}
	defer key.Close()

	state := &ProxyState{}
	if v, _, err := key.GetIntegerValue("ProxyEnable"); err == nil {
		state.ProxyEnable = proxyValue{Existed: true, Value: fmt.Sprintf("%d", v)}
	}
	if v, _, err := key.GetStringValue("ProxyServer"); err == nil {
		state.ProxyServer = proxyValue{Existed: true, Value: v}
	}
	if v, _, err := key.GetStringValue("ProxyOverride"); err == nil {
		state.ProxyOverride = proxyValue{Existed: true, Value: v}
	}
	return state, nil
}

func openSettingsKey(access uint32) (registry.Key, error) {
	return registry.OpenKey(registry.CURRENT_USER, internetSettings, access)
}

func writeProxyServer(value string) error {
	key, err := openSettingsKey(registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue("ProxyServer", value)
}

func writeProxyOverride(value string) error {
	key, err := openSettingsKey(registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetStringValue("ProxyOverride", value)
}

func writeProxyEnable(value string) error {
	var enable uint64
	switch value {
	case "1":
		enable = 1
	case "0":
		enable = 0
	default:
		return errors.Errorf("invalid ProxyEnable value %q", value)
	}
	key, err := openSettingsKey(registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	return key.SetDWordValue("ProxyEnable", uint32(enable))
}

func deleteValue(name string) error {
	key, err := openSettingsKey(registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	err = key.DeleteValue(name)
	if err == registry.ErrNotExist {
		return nil
	}
	return err
}

// notifyInternetSettings 通知 WinINet 代理设置已变更并立即刷新。
func notifyInternetSettings() {
	wininet := syscall.NewLazyDLL("wininet.dll")
	proc := wininet.NewProc("InternetSetOptionW")
	const (
		internetOptionSettingsChanged = 39
		internetOptionRefresh         = 37
	)
	// 忽略返回值：通知失败不影响注册表本身，系统最终也会重新读取
	proc.Call(0, internetOptionSettingsChanged, 0, 0)
	proc.Call(0, internetOptionRefresh, 0, 0)
	// 给系统一点时间应用变更
	time.Sleep(50 * time.Millisecond)
}
