package handler

import (
	"ElmoBeacon/service"
)

// SyncRecords 通过内置 HTTPS 抓包获取游戏凭证后，从服务器同步抽卡记录
func (a *App) SyncRecords(uid uint64) (*service.SyncResult, error) {
	syncResult, err := service.SyncWithCapture(a.ctx, uid)
	if err != nil {
		return nil, err
	}

	return syncResult, nil
}

// CancelCapture 取消正在进行的抓包等待
func (a *App) CancelCapture() {
	service.CancelCapture()
}

// ClearTokenCache 清除本地缓存的抓包凭证，下次同步将重新抓包
func (a *App) ClearTokenCache() error {
	return service.ClearTokenCache()
}

// GetUserTokenStatus 查询本地是否已保存该 UID 的抓包凭证
func (a *App) GetUserTokenStatus(uid uint64) (service.UserTokenStatus, error) {
	return service.GetUserTokenStatus(uid), nil
}

// ImportRecords 导入外部抽卡记录
func (a *App) ImportRecords(uid uint64, server string, importData service.ImportFile) (*service.ImportResult, error) {
	importResult, err := service.ImportRecords(uid, server, importData)
	if err != nil {
		return nil, err
	}
	return importResult, nil
}
