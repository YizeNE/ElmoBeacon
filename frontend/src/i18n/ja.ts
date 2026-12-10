export default {
    window: {
        title: 'ElmoBeacon'
    },
    github: {
        title: 'GitHub リポジトリを表示',
        error: 'リポジトリへのアクセスに失敗しました'
    },
    server: {
        cn: 'China',
        us: 'America',
        intl: 'Global',
        jp: 'Japan',
        kr: 'Korea',
        tw: 'Asia'
    },
    gacha: {
        type: {
            1: '常駐訪問',
            3: '限定訪問',
            4: '軍備拡張',
            5: 'スタートダッシュ訪問',
            6: '選択訪問・人形',
            7: '選択訪問・装備',
            8: 'ミステリーボックス',
            9: '新私服配給',
        },
        statistic: {
            totalCount: 'Total Counter',
            pityCount: 'Pity Counter',
            rank5Data: '5-star Data',
            rank4Data: '4-star Data',
            rank3Data: '3-star Data',
            rank5Avg: 'Avg Pulls per 5-star',
            upRank5Avg: 'Avg Pulls per Up 5-star',
            nonUpRate: 'NonUp 5-star Rate',
        },
        records: {
            title: 'Pull Records'
        }
    },
    sync: {
        button: {
            title: 'Synchronize Records',
            tip: 'Pull records from the server and stops when it matches the latest record in the local database'
        },
        status: {
            capture: {
                preparing: "キャプチャ環境を準備しています...",
                certPrompt: "ポップアップで証明書のインストールを許可してください...",
                waiting: "待機中... ゲーム内でガチャ記録ページを開いてください",
                captured: "リクエストを取得しました。同期中...",
                usingCache: "保存済みの認証情報で同期中...",
                tokenExpired: "保存済みの認証情報が無効です。キャプチャを再開します..."
            },
            checkingUser: "ユーザー情報を確認中...",
            readingPoolTypes: "カードプールタイプを取得中...",
            fetchingPool: {
                1: "常駐訪問の記録を同期中...",
                2: "",
                3: "限定訪問の記録を同期中...",
                4: "軍備拡張の記録を同期中...",
                5: "スタートダッシュ訪問の記録を同期中...",
                6: "選択訪問・人形の記録を同期中...",
                7: "選択訪問・装備の記録を同期中...",
                8: "ミステリーボックスの記録を同期中...",
                9: "新私服配給の記録を同期中...",
                10: ""
            }
        },
        result: {
            success: {
                title: '{server} {uid} Synchronization Success',
                changed: '{count} new records added for {poolType}',
                unchanged: 'No new records added'
            },
            error: {
                cn: 'Synchronization Error(CN)',
                os: 'Synchronization Error(OS)'
            }
        },
        dialog: {
            title: "記録を同期",
            uid: "UID",
            uidPlaceholder: "UIDを入力してください",
            steps: "手順",
            step1: "初回同期時はキャプチャ証明書のインストール確認が出るので「はい」を選択してください",
            step2: "認証情報が無い/拒否された場合は自動的にキャプチャします：まず「同期開始」をクリックしてから、ゲーム内でガチャ記録ページを開いてください（UID は現在ログイン中のアカウントを入力）",
            step3: "認証情報は UID 単位でローカルDBに保存され自動更新されます。アカウントごとに別の UID で同期すれば、繰り返しキャプチャする必要はありません",
            recapture: "認証情報を強制的に再取得",
            recaptureHint: "失効時は自動で再取得されるので基本チェック不要。同期結果が常に不正常（新規なしと表示される等）の場合にチェックして認証情報を強制更新してください",
            tokenSaved: "ローカルに認証情報が保存済み（{server}）、今回の同期はそれを使用します",
            tokenMissing: "ローカルに認証情報がありません。今回の同期は自動的にキャプチャします",
            cancel: "キャンセル",
            startSync: "同期開始",
            syncing: "同期中...",
            cancelling: "キャンセル中...",
            uidRequired: "UIDは必須です",
            syncError: "同期エラー"
        },
        error: {
            timeout: "タイムアウト：ガチャリクエストをキャプチャできませんでした。ゲームが起動しているか確認し、ガチャ記録ページを開いて再試してください",
            certDeclined: "証明書のインストールが拒否されたため、同期を続行できません",
            certInstall: "キャプチャ証明書のインストールに失敗しました",
            alreadyRunning: "既に同期タスクが実行中です",
            startFailed: "キャプチャサービスの起動に失敗しました",
            proxyFailed: "システムプロキシの一時変更に失敗しました",
            unsupported: "このガチャAPIのサーバーを特定できませんでした",
            gameLog: "ゲームログが見つかりません。先にゲームを一度起動してください",
            token: "認証情報がサーバーに拒否されました。再取得して再試行してください"
        }
    },
    import: {
        button: {
            title: "インポート記録"
        },
        loading: "インポートしてマージ中...",
        dialog: {
            title: "インポート記録",
            uid: "UID",
            uidPlaceholder: "UIDを入力してください",
            server: "サーバー",
            file: "記録ファイル",
            filePlaceholder: "インポートする記録ファイルを選択してください",
            fileSelected: "ファイル選択済み",
            browse: "参照",
            tips: "この項目は他のガチャ統計ツールからの記録のインポートのみ対応しています（現在は GFL2 HELP）。新規記録の取得はできません。新規取得には「記録の同期」を使用してください。無関係なファイルを選択しないでください。",
            cancel: "キャンセル",
            startImport: "インポート開始",
            importing: "インポート中...",
            uidRequired: "UIDは必須です",
            fileRequired: "インポートファイルを選択してください",
            importError: "インポートエラー",
            invalidJson: "ファイル形式が不正です。正しい記録ファイルを選択してください"
        },
        result: {
            success: {
                title: "{server} {uid} インポート成功",
                changed: "{poolType}：マージ成功 {successCount} 件、失敗 {failCount} 件",
                unchanged: "新規データなし"
            }
        }
    },
    theme: {
        change: "テーマを変更",
        custom: "カスタムテーマ",
        from: "開始色",
        to: "終了色",
        preview: "プレビュー",
        popular: "人気グラデーション",
        apply: "適用",
        cancel: "キャンセル"
    },
    user: {
        change: "ユーザー切替",
        deleteTitle: "ユーザー削除",
        deleteHint: "このユーザーとすべてのガチャ記録を削除しますか？",
        confirmBtn: "確認",
        cancelBtn: "キャンセル",
        deleteSuccess: "削除しました"
    },
    language: {
        change: "言語変更"
    },
}