package service

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/pkg/errors"
	"github.com/rs/zerolog/log"
)

const (
	gameLogPathCN      = "AppData/LocalLow/SunBorn/少女前线2：追放/Player.log"
	gameLogPathOversea = "AppData/LocalLow/SunBorn/EXILIUM/Player.log"
)

const exprGameDataDir = `\[Subsystems] Discovering subsystems at path (.+)/UnitySubsystems`

type gameServer string

const (
	GameServerCN     gameServer = "cn"   //DarkWinter China
	GameServerUS     gameServer = "us"   //DarkWinter USA
	GameServerGlobal gameServer = "intl" //HaoPlay Global
	GameServerJP     gameServer = "jp"   //HaoPlay Japan
	GameServerKR     gameServer = "kr"   //HaoPlay Korea
	GameServerAsia   gameServer = "tw"   //HaoPlay Asia
)

type GameUserInfo struct {
	Uid             uint64
	GameServer      gameServer
	GameDataDir     string
	GameAccessToken string
	GachaRecordUrl  string
}

func GetGameDataDir(server gameServer) (string, error) {
	userHome, err := os.UserHomeDir()
	if err != nil {
		log.Error().Err(err).Msg("failed to get user home dir when get game data dir")
		return "", errors.New("Failed to get user home dir")
	}

	var logPath string
	if server == GameServerCN {
		logPath = filepath.Join(userHome, gameLogPathCN)
	} else {
		logPath = filepath.Join(userHome, gameLogPathOversea)
	}

	logDataBytes, err := os.ReadFile(logPath)
	if err != nil {
		log.Error().Err(err).Str("server", string(server)).Msg("failed to read game log file when get game data dir")
		return "", errors.Errorf("Failed to read game log file(%s)", server)
	}

	regexpGameDataDir, err := regexp.Compile(exprGameDataDir)
	if err != nil {
		log.Error().Err(err).Msg("failed to compile exprGameDataDir when get game data dir")
		return "", errors.New("Failed to compile exprGameDataDir")
	}

	resultGameDataDir := regexpGameDataDir.FindSubmatch(logDataBytes)
	if resultGameDataDir == nil {
		log.Error().Str("server", string(server)).Msg("failed to find game data directory when get game data dir")
		return "", errors.Errorf("Failed to find game data directory(%s)", server)
	}

	return filepath.Join(string(resultGameDataDir[1]), "LocalCache/Data"), nil
}

// ServerFromGachaURL 根据抽卡记录接口地址判断所属服务器。
func ServerFromGachaURL(gachaRecordUrl string) (gameServer, error) {
	switch {
	case strings.Contains(gachaRecordUrl, "gf2-gacha-record-us"):
		return GameServerUS, nil
	case strings.Contains(gachaRecordUrl, "gf2-gacha-record-intl"):
		return GameServerGlobal, nil
	case strings.Contains(gachaRecordUrl, "gf2-gacha-record-jp"):
		return GameServerJP, nil
	case strings.Contains(gachaRecordUrl, "gf2-gacha-record-kr"):
		return GameServerKR, nil
	case strings.Contains(gachaRecordUrl, "gf2-gacha-record-asia"):
		return GameServerAsia, nil
	case strings.Contains(gachaRecordUrl, "gf2-gacha-record"):
		return GameServerCN, nil
	default:
		log.Error().Str("url", gachaRecordUrl).Msg("failed to determine server from gacha url")
		return "", errors.Errorf("Failed to determine server,gacha url:%s", gachaRecordUrl)
	}
}
