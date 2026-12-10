export default {
    window: {
        title: '艾莫信標'
    },
    github: {
        title: '查看 GitHub 儲存庫',
        error: '存取儲存庫失敗'
    },
    server: {
        cn: '陸服',
        us: '美服',
        intl: '全球服',
        jp: '日服',
        kr: '韓服',
        tw: '亞服'
    },
    gacha: {
        type: {
            1: '常規採購',
            3: '定向採購',
            4: '軍備提升',
            5: '初始採購',
            6: '自選採購·人形',
            7: '自選採購·軍備',
            8: '神秘箱',
            9: '新裝採購',
        },
        statistic: {
            totalCount: '總抽數',
            pityCount: '保底進度',
            rank5Data: '五星數據',
            rank4Data: '四星數據',
            rank3Data: '三星數據',
            rank5Avg: '五星平均抽數',
            upRank5Avg: '限定五星平均抽數',
            nonUpRate: '五星歪率',
        },
        loading: '載入中...',
        records: {
            title: '抽卡記錄',
            tip: '官方服務器僅保存近六個月內的記錄，請妥善保存本地記錄以免丟失'
        }
    },
    sync: {
        button: {
            title: '同步記錄',
            tip: '從伺服器拉取抽卡記錄，匹配到本地數據庫最新記錄後停止'
        },
        status: {
            "capture": {
                "preparing": "正在準備抓包環境...",
                "certPrompt": "請在彈出的視窗中允許安裝憑證...",
                "waiting": "監聽中，請在遊戲內開啟抽卡紀錄頁面...",
                "captured": "已擷取請求，正在同步...",
                "usingCache": "正在使用已保存的憑證同步...",
                "tokenExpired": "已保存的憑證已失效，重新進入抓包..."
            },
            "checkingUser": "正在驗證使用者資訊...",
            readingPoolTypes: "正在取得卡池類型...",
            fetchingPool: {
                1: "正在同步常規採購紀錄...",
                2: "",
                3: "正在同步定向採購紀錄...",
                4: "正在同步軍備提升紀錄...",
                5: "正在同步初始採購紀錄...",
                6: "正在同步自選採購·人形紀錄...",
                7: "正在同步自選採購·軍備紀錄...",
                8: "正在同步神秘箱紀錄...",
                9: "正在同步新裝採購紀錄...",
                10: ""
            }
        },
        result: {
            success: {
                title: '{server} {uid} 同步成功',
                changed: '{poolType} 新增 {count} 條',
                unchanged: '无無新增數據'
            },
            error: {
                cn: '陸服同步出錯',
                os: '國際服同步出錯'
            }
        },
        dialog: {
            "title": "同步記錄",
            "uid": "UID",
            "uidPlaceholder": "請輸入您的UID",
            "steps": "操作步驟",
            "step1": "首次同步會彈窗請求安裝抓包憑證，選擇「是」即可",
            "step2": "憑證缺失或被拒絕時會自動抓包：先點擊「開始同步」，再在遊戲內開啟抽卡紀錄頁面（UID 請填遊戲當前登入的帳號）",
            "step3": "憑證按 UID 保存在本地資料庫並自動續期；多個帳號請用各自的 UID 分別同步，無需重複抓包",
            "recapture": "強制重新抓取憑證",
            "recaptureHint": "憑證過期會自動重新抓取，一般無需勾選；若同步結果長期異常（如一直顯示無新增），可勾選以強制刷新憑證",
            "tokenSaved": "本地已保存憑證（{server}），本次同步將直接使用",
            "tokenMissing": "本地暫無憑證，本次同步將自動進入抓包",
            "cancel": "取消",
            "startSync": "開始同步",
            "syncing": "同步中...",
            "cancelling": "正在取消...",
            "uidRequired": "UID不能為空",
            "syncError": "同步錯誤"
        },
        error: {
            "timeout": "等待逾時：未擷取到抽卡請求。請確認遊戲已啟動，並在遊戲內開啟抽卡紀錄頁面後重試",
            "certDeclined": "未同意安裝抓包憑證，無法繼續同步",
            "certInstall": "抓包憑證安裝失敗",
            "alreadyRunning": "已有同步任務正在進行中",
            "startFailed": "抓包服務啟動失敗",
            "proxyFailed": "暫時修改系統代理失敗，請檢查系統代理設定",
            "unsupported": "無法識別該抽卡介面對應的伺服器",
            "gameLog": "未找到遊戲日誌，請先啟動一次遊戲再同步",
            "token": "憑證被伺服器拒絕，請重新擷取後重試"
        }
    },
    import: {
        button: {
            title: "匯入記錄"
        },
        loading: "正在匯入合併...",
        dialog: {
            title: "匯入記錄",
            uid: "UID",
            uidPlaceholder: "請輸入您的UID",
            server: "伺服器",
            file: "記錄檔案",
            filePlaceholder: "請選擇要匯入的記錄檔案",
            fileSelected: "已選擇檔案",
            browse: "瀏覽",
            tips: "該選項僅能從其他抽卡統計來源匯入記錄（目前支援 GFL2 HELP），不能用於取得新記錄；取得新記錄請使用「同步記錄」。請勿選擇無關檔案以免造成資料損壞。",
            cancel: "取消",
            startImport: "開始匯入",
            importing: "匯入中...",
            uidRequired: "UID不能為空",
            fileRequired: "請選擇匯入檔案",
            importError: "匯入錯誤",
            invalidJson: "檔案格式錯誤，請選擇正確的記錄檔案"
        },
        result: {
            success: {
                title: "{server} {uid} 匯入成功",
                changed: "{poolType}：合併成功 {successCount} 條，失敗 {failCount} 條",
                unchanged: "無新增資料"
            }
        }
    },
    version: {
        checkUpdate: '檢查更新',
        update: {
            notify: '發現新版本',
            changelog: '更新日誌',
            latest: '已是最新版本',
            confirm: '更新',
            cancel: '取消',
            downloading: "正在下載更新",
            installing: "正在安裝更新"
        },
    },
    theme: {
        change: "更改主題",
        custom: "自訂主題",
        from: "起始顏色",
        to: "結束顏色",
        preview: "預覽效果",
        popular: "流行漸變",
        apply: "應用",
        cancel: "取消"
    },
    user: {
        change: "切換使用者",
        deleteTitle: "刪除使用者",
        deleteHint: "確認刪除此使用者及其所有抽卡紀錄？",
        confirmBtn: "確認",
        cancelBtn: "取消",
        deleteSuccess: "刪除成功"
    },
    language: {
        change: "更改語言"
    }
}