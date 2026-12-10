package service

import (
	"ElmoBeacon/db"
	"ElmoBeacon/model"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

// UserToken 是抽卡记录接口凭证，按用户持久化在 user 表
// （LastBBSToken 存访问令牌，GachaRecordUrl 存完整接口地址）。
type UserToken struct {
	Server        string
	URL           string
	Authorization string
}

// UserTokenStatus 是前端展示用的凭证状态。
type UserTokenStatus struct {
	HasToken bool   `json:"hasToken"`
	Server   string `json:"server"`
}

// GetUserTokenStatus 查询该 UID 本地是否已保存可用凭证。
// 与同步时的判断逻辑保持一致（唯一服务器且凭证字段完整）。
func GetUserTokenStatus(uid uint64) UserTokenStatus {
	if uid == 0 {
		return UserTokenStatus{}
	}
	if tok, ok := loadUserToken(uid); ok {
		return UserTokenStatus{HasToken: true, Server: tok.Server}
	}
	return UserTokenStatus{}
}

// loadUserToken 读取该 UID 的缓存凭证。
// 仅当 UID 在本地库中唯一对应一个服务器且该行存有凭证时返回 true。
func loadUserToken(uid uint64) (UserToken, bool) {
	var users []model.User
	if err := db.Engine.Where("uid = ?", uid).Find(&users); err != nil {
		log.Error().Err(err).Uint64("uid", uid).Msg("failed to query user when loading cached token")
		return UserToken{}, false
	}
	if len(users) != 1 {
		// 无记录或关联多个服务器时不使用缓存，走抓包流程避免用错凭证
		return UserToken{}, false
	}
	u := users[0]
	if u.LastBBSToken == "" || u.GachaRecordUrl == "" {
		return UserToken{}, false
	}
	return UserToken{
		Server:        u.GameServer,
		URL:           u.GachaRecordUrl,
		Authorization: u.LastBBSToken,
	}, true
}

// saveUserToken 把抓包获取的凭证写入该 UID 的 user 记录（不存在则创建）。
func saveUserToken(uid uint64, server, gachaURL, authorization string) error {
	cond := model.User{GameServer: server, Uid: uid}
	var user model.User
	has, err := db.Engine.Get(&cond)
	if err != nil {
		return errors.Wrap(err, "failed to query user when saving token")
	}
	if has {
		user = cond
		user.LastBBSToken = authorization
		user.GachaRecordUrl = gachaURL
		if _, err := db.Engine.ID(user.Id).AllCols().Update(&user); err != nil {
			return errors.Wrap(err, "failed to update user token")
		}
		return nil
	}

	user = model.User{
		Uid:            uid,
		GameServer:     server,
		LastBBSToken:   authorization,
		GachaRecordUrl: gachaURL,
	}
	if _, err := db.Engine.Insert(&user); err != nil {
		return errors.Wrap(err, "failed to insert user token")
	}
	return nil
}

// clearUserToken 清除该 UID 的缓存凭证（凭证被服务器拒绝时调用）。
func clearUserToken(uid uint64) {
	var users []model.User
	if err := db.Engine.Where("uid = ?", uid).Find(&users); err != nil {
		log.Error().Err(err).Uint64("uid", uid).Msg("failed to query user when clearing token")
		return
	}
	for i := range users {
		users[i].LastBBSToken = ""
		users[i].GachaRecordUrl = ""
		if _, err := db.Engine.ID(users[i].Id).AllCols().Update(&users[i]); err != nil {
			log.Error().Err(err).Int64("id", users[i].Id).Msg("failed to clear user token")
		}
	}
}

// ClearTokenCache 清除全部本地缓存凭证（供前端“重新抓取凭证”使用）。
func ClearTokenCache() error {
	var users []model.User
	if err := db.Engine.Find(&users); err != nil {
		return errors.Wrap(err, "failed to query users when clearing token cache")
	}
	for i := range users {
		if users[i].LastBBSToken == "" && users[i].GachaRecordUrl == "" {
			continue
		}
		users[i].LastBBSToken = ""
		users[i].GachaRecordUrl = ""
		if _, err := db.Engine.ID(users[i].Id).AllCols().Update(&users[i]); err != nil {
			return errors.Wrap(err, "failed to clear user token")
		}
	}
	return nil
}
