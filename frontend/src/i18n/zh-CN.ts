export default {
    window: {
        title: '艾莫信标',
    },
    github: {
        title: '查看GitHub仓库',
        error: '访问仓库失败'
    },
    server: {
        cn: '国服',
        us: '美服',
        intl: '全球服',
        jp: '日服',
        kr: '韩服',
        tw: '亚服'
    },
    gacha: {
        type: {
            1: '常规采购',
            3: '定向采购',
            4: '军备提升',
            5: '初始采购',
            6: '自选采购·人形',
            7: '自选采购·军备',
            8: '神秘箱',
            9: '新装采购'
        },
        statistic: {
            totalCount: '总抽数',
            pityCount: '保底进度',
            rank5Data: '五星数据',
            rank4Data: '四星数据',
            rank3Data: '三星数据',
            rank5Avg: '五星平均抽数',
            upRank5Avg: '限定五星平均抽数',
            nonUpRate: '五星歪率',
        },
        loading: '加载中...',
        records: {
            title: '抽卡记录',
            tip: '官方服务器仅保存近六个月内的记录，请妥善保存本地记录以免丢失'
        }
    },
    sync: {
        button: {
            title: '同步记录',
            tip: '从服务器拉取抽卡记录，匹配到本地数据库最新记录后停止'
        },
        status: {
            capture: {
                preparing: "正在准备抓包环境...",
                certPrompt: "请在弹出的窗口中允许安装证书...",
                waiting: "监听中，请在游戏内打开抽卡记录页面...",
                captured: "已捕获请求，正在同步...",
                usingCache: "正在使用已保存的凭证同步...",
                tokenExpired: "已保存的凭证已失效，重新进入抓包..."
            },
            checkingUser: "正在验证用户信息...",
            readingPoolTypes: "正在获取卡池类型...",
            fetchingPool: {
                1: "正在同步常规采购记录...",
                2: "",
                3: "正在同步定向采购记录...",
                4: "正在同步军备提升记录...",
                5: "正在同步初始采购记录...",
                6: "正在同步自选采购·人形记录...",
                7: "正在同步自选采购·军备记录...",
                8: "正在同步神秘箱记录...",
                9: "正在同步新装采购记录...",
                10: ""
            }
        },
        result: {
            success: {
                title: '{server} {uid} 同步成功',
                changed: '{poolType} 新增 {count} 条',
                unchanged: '无新增数据'
            },
            error: {
                cn: '国服同步出错',
                os: '国际服同步出错'
            }
        },
        // 新增弹窗相关的翻译
        dialog: {
            title: '同步记录',
            uid: 'UID',
            uidPlaceholder: '请输入您的UID',
            steps: '操作步骤',
            step1: '首次同步会弹窗请求安装抓包证书，选择「是」即可',
            step2: '凭证缺失或被拒绝时会自动抓包：先点击「开始同步」，再在游戏内打开抽卡记录页面（UID 请填游戏当前登录的账号）',
            step3: '凭证按 UID 保存在本地数据库并自动续期；多个账号请用各自的 UID 分别同步，无需重复抓包',
            recapture: '强制重新抓取凭证',
            recaptureHint: '凭证过期会自动重新抓取，一般无需勾选；若同步结果长期异常（如一直显示无新增），可勾选以强制刷新凭证',
            tokenSaved: '本地已保存凭证（{server}），本次同步将直接使用',
            tokenMissing: '本地暂无凭证，本次同步将自动进入抓包',
            cancel: '取消',
            startSync: '开始同步',
            syncing: '同步中...',
            cancelling: '正在取消...',
            uidRequired: 'UID不能为空',
            syncError: '同步错误'
        },
        error: {
            timeout: '等待超时：未捕获到抽卡请求。请确认游戏已启动，并在游戏内打开抽卡记录页面后重试',
            certDeclined: '未同意安装抓包证书，无法继续同步',
            certInstall: '抓包证书安装失败',
            alreadyRunning: '已有同步任务正在进行中',
            startFailed: '抓包服务启动失败',
            proxyFailed: '临时修改系统代理失败，请检查系统代理设置',
            unsupported: '无法识别该抽卡接口对应的服务器',
            gameLog: '未找到游戏日志，请先启动一次游戏再同步',
            token: '凭证被服务器拒绝，请重新抓取后重试'
        }
    },
    import: {
        button: {
            title: '导入记录',
        },
        loading: '正在导入合并...',
        dialog: {
            title: '导入记录',
            uid: 'UID',
            uidPlaceholder: '请输入您的UID',
            server: '服务器',
            file: '记录文件',
            filePlaceholder: '请选择要导入的记录文件',
            fileSelected: '已选择文件',
            browse: '浏览',
            tips: '该选项仅能从其他抽卡统计来源导入记录（目前支持 GFL2 HELP），不能用于获取新记录；获取新记录请使用「同步记录」。请勿选择无关文件以免造成数据损坏。',
            cancel: '取消',
            startImport: '开始导入',
            importing: '导入中...',
            uidRequired: 'UID不能为空',
            fileRequired: '请选择导入文件',
            importError: '导入错误',
            invalidJson: '文件格式错误，请选择正确的记录文件'
        },
        result: {
            success: {
                title: '{server} {uid} 导入成功',
                changed: '{poolType}：合并成功 {successCount} 条，失败 {failCount} 条',
                unchanged: '无新增数据'
            }
        }
    },
    version: {
        checkUpdate: '检查更新',
        update: {
            notify: '发现新版本',
            changelog: '更新日志',
            latest: '已是最新版本',
            confirm: '更新',
            cancel: '取消',
            downloading: "正在下载更新",
            installing: "正在安装更新"
        },
    },
    theme: {
        change: "更改主题",
        custom: "自定义主题",
        from: "起始颜色",
        to: "结束颜色",
        preview: "预览效果",
        popular: "流行渐变",
        apply: "应用",
        cancel: "取消"
    },
    user: {
        change: "切换用户",
        deleteTitle: "删除用户",
        deleteHint: "确认删除此用户及其所有抽卡记录?",
        confirmBtn: "确认",
        cancelBtn: "取消",
        deleteSuccess: "删除成功"
    },
    language: {
        change: "更改语言"
    }
}