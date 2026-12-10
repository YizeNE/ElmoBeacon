package service

import (
	"ElmoBeacon/capture"
	"ElmoBeacon/request"
	"context"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// captureTimeout 等待游戏发起抽卡记录请求的最长时间。
const captureTimeout = 5 * time.Minute

var (
	captureMu       sync.Mutex
	captureCancelCh chan struct{}
	captureDoneCh   chan struct{}
	captureActive   atomic.Bool
)

// captureConfigDir 返回抓包相关文件（证书、代理状态）的存放目录。
func captureConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", errors.Wrap(err, "failed to get user config dir")
	}
	dir := filepath.Join(base, "MccWiki", "ElmoBeacon", "capture")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", errors.Wrap(err, "failed to create capture config dir")
	}
	return dir, nil
}

func proxyStatePath() (string, error) {
	dir, err := captureConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, capture.ProxyStateFile), nil
}

// askCertConsent 弹窗征求用户同意安装抓包证书。
func askCertConsent(ctx context.Context) (bool, error) {
	result, err := runtime.MessageDialog(ctx, runtime.MessageDialogOptions{
		Type:    runtime.QuestionDialog,
		Title:   "ElmoBeacon",
		Message: "首次同步需要将抓包证书（ElmoBeacon Capture CA）安装到当前用户的“受信任的根证书颁发机构”，用于解密游戏的 HTTPS 请求。\n是否继续？\n\nThe first sync needs to install the capture certificate (ElmoBeacon Capture CA) into the current user's Trusted Root store in order to decrypt the game's HTTPS traffic.\nContinue?",
	})
	if err != nil {
		return false, errors.Wrap(err, "failed to show cert consent dialog")
	}
	return result == "Yes", nil
}

// SyncWithCapture 同步抽卡记录：优先复用本地缓存的接口凭证直接同步，
// 凭证缺失或已被服务器拒绝时才启动内置 HTTPS 抓包获取新凭证。
// 错误信息为稳定的前端映射码（capture.*）。
func SyncWithCapture(ctx context.Context, uid uint64) (*SyncResult, error) {
	if !captureActive.CompareAndSwap(false, true) {
		return nil, errors.New("capture.running")
	}
	defer captureActive.Store(false)

	cancelCh := make(chan struct{})
	doneCh := make(chan struct{})
	captureMu.Lock()
	captureCancelCh = cancelCh
	captureDoneCh = doneCh
	captureMu.Unlock()
	defer func() {
		captureMu.Lock()
		if captureCancelCh == cancelCh {
			captureCancelCh = nil
		}
		if captureDoneCh == doneCh {
			captureDoneCh = nil
		}
		captureMu.Unlock()
		close(doneCh)
	}()

	// 优先使用 user 表中缓存的凭证，避免每次都依赖抓包
	if cached, ok := loadUserToken(uid); ok {
		emitSyncStatus(ctx, "sync.status.capture.usingCache")
		log.Info().Str("server", cached.Server).Msg("trying cached token")

		gameDataDir, err := GetGameDataDir(gameServer(cached.Server))
		if err != nil {
			log.Error().Err(err).Str("server", cached.Server).Msg("failed to get game data dir with cached token")
			return nil, errors.New("capture.gamelog")
		}
		cachedInfo := &GameUserInfo{
			Uid:             uid,
			GameServer:      gameServer(cached.Server),
			GameDataDir:     gameDataDir,
			GameAccessToken: cached.Authorization,
			GachaRecordUrl:  cached.URL,
		}
		result, err := SyncRecords(ctx, cachedInfo)
		if err == nil {
			return result, nil
		}
		if errors.Is(err, ErrTokenInvalid) {
			// 凭证已失效：清除该用户的缓存并回退到抓包流程
			log.Info().Uint64("uid", uid).Msg("cached token rejected, falling back to capture")
			clearUserToken(uid)
			emitSyncStatus(ctx, "sync.status.capture.tokenExpired")
		} else {
			return nil, err
		}
	}

	// 正在准备抓包环境
	emitSyncStatus(ctx, "sync.status.capture.preparing")

	cfgDir, err := captureConfigDir()
	if err != nil {
		log.Error().Err(err).Msg("failed to get capture config dir")
		return nil, errors.New("capture.start")
	}

	// 加载/生成抓包根证书并确保其受信任（首次需用户同意）
	ca, err := capture.LoadOrCreateCA(cfgDir)
	if err != nil {
		log.Error().Err(err).Msg("failed to load capture ca")
		return nil, errors.New("capture.start")
	}
	consentPath := filepath.Join(cfgDir, "cert-consent")
	if err := capture.EnsureCATrusted(ca.CertPEMPath(), consentPath, func() (bool, error) {
		emitSyncStatus(ctx, "sync.status.capture.certPrompt")
		return askCertConsent(ctx)
	}); err != nil {
		if errors.Is(err, capture.ErrCertDeclined) || errors.Is(err, capture.ErrCertInstall) {
			return nil, err
		}
		log.Error().Err(err).Msg("failed to ensure capture ca trusted")
		return nil, errors.New("capture.cert.install")
	}

	// 在修改系统代理之前读取原有代理，用于级联转发
	upstream, err := request.GetSystemProxy()
	if err != nil {
		log.Warn().Err(err).Msg("failed to read system proxy, capture will dial directly")
		upstream = nil
	}

	// 启动本地 MITM 代理
	proxy, err := capture.NewServer(ca, upstream)
	if err != nil {
		log.Error().Err(err).Msg("failed to start capture proxy")
		return nil, errors.New("capture.start")
	}
	defer proxy.Close()

	// 临时把系统代理指向本地抓包代理
	statePath, err := proxyStatePath()
	if err != nil {
		return nil, errors.New("capture.proxy")
	}
	if err := capture.SaveAndEnable(statePath, proxy.Port()); err != nil {
		log.Error().Err(err).Msg("failed to enable system proxy for capture")
		return nil, errors.New("capture.proxy")
	}
	restored := false
	defer func() {
		if !restored {
			if err := capture.Restore(statePath); err != nil {
				log.Error().Err(err).Msg("failed to restore system proxy after capture")
			}
		}
	}()

	// 等待游戏请求
	emitSyncStatus(ctx, "sync.status.capture.waiting")

	var captured capture.Captured
	select {
	case captured = <-proxy.Captured():
	case <-time.After(captureTimeout):
		if err := capture.Restore(statePath); err != nil {
			log.Error().Err(err).Msg("failed to restore system proxy on capture timeout")
		}
		restored = true
		log.Warn().Msg("capture timed out without gacha request")
		return nil, errors.New("capture.timeout")
	case <-cancelCh:
		if err := capture.Restore(statePath); err != nil {
			log.Error().Err(err).Msg("failed to restore system proxy on capture cancel")
		}
		restored = true
		return nil, errors.New("capture.cancelled")
	case <-ctx.Done():
		if err := capture.Restore(statePath); err != nil {
			log.Error().Err(err).Msg("failed to restore system proxy on capture context done")
		}
		restored = true
		return nil, errors.New("capture.cancelled")
	}

	// 捕获成功，立即恢复系统代理，后续同步流量直连
	if err := capture.Restore(statePath); err != nil {
		log.Error().Err(err).Msg("failed to restore system proxy after capture")
	}
	restored = true

	log.Info().Str("url", captured.URL).Str("host", captured.Host).Msg("gacha request captured")
	emitSyncStatus(ctx, "sync.status.capture.captured")

	// 解析服务器并读取游戏数据目录
	server, err := ServerFromGachaURL(captured.URL)
	if err != nil {
		return nil, errors.New("capture.unsupported")
	}

	// 把新凭证写入 user 表，下次同步直接复用，无需重复抓包
	if err := saveUserToken(uid, string(server), captured.URL, captured.Authorization); err != nil {
		log.Warn().Err(err).Msg("failed to save captured token to user")
	}

	gameDataDir, err := GetGameDataDir(server)
	if err != nil {
		log.Error().Err(err).Str("server", string(server)).Msg("failed to get game data dir when sync with capture")
		return nil, errors.New("capture.gamelog")
	}

	gameUserInfo := &GameUserInfo{
		Uid:             uid,
		GameServer:      server,
		GameDataDir:     gameDataDir,
		GameAccessToken: captured.Authorization,
		GachaRecordUrl:  captured.URL,
	}

	return SyncRecords(ctx, gameUserInfo)
}

// CancelCapture 取消正在进行的抓包等待。
func CancelCapture() {
	captureMu.Lock()
	defer captureMu.Unlock()
	if captureCancelCh != nil {
		close(captureCancelCh)
		captureCancelCh = nil
	}
}

// ShutdownCapture 在应用退出时取消抓包并恢复系统代理。
func ShutdownCapture() {
	CancelCapture()

	captureMu.Lock()
	done := captureDoneCh
	captureMu.Unlock()
	if done != nil {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
			log.Warn().Msg("timed out waiting for capture shutdown")
		}
	}

	statePath, err := proxyStatePath()
	if err != nil {
		return
	}
	if err := capture.Restore(statePath); err != nil {
		log.Error().Err(err).Msg("failed to restore system proxy on shutdown")
	}
}

// RecoverProxyState 在应用启动时恢复上次异常退出遗留的系统代理配置，
// 并清理早期版本遗留的凭证缓存文件（凭证已改为存储在 user 表）。
func RecoverProxyState() {
	statePath, err := proxyStatePath()
	if err == nil {
		if err := capture.Restore(statePath); err != nil {
			log.Error().Err(err).Msg("failed to recover stale system proxy state")
		}
	}

	// 早期开发版本把凭证缓存存为 JSON 文件，其中含明文令牌，迁移后应删除
	if dir, err := captureConfigDir(); err == nil {
		legacyCache := filepath.Join(dir, "token-cache.json")
		if err := os.Remove(legacyCache); err != nil && !os.IsNotExist(err) {
			log.Warn().Err(err).Msg("failed to remove legacy token cache file")
		}
	}
}
