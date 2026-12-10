export default {
    window: {
        title: 'ElmoBeacon'
    },
    github: {
        title: 'View GitHub Repository',
        error: 'Failed to access repository'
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
            1: 'Standard Procurement',
            3: 'Targeted Procurement',
            4: 'Military Upgrade',
            5: 'Beginner Procurement',
            6: 'Custom Procurement - Dolls',
            7: 'Custom Procurement - Weapon',
            8: 'Mystery Box',
            9: 'Outfit Procurement',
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
        loading: 'loading...',
        records: {
            title: 'Pull Records',
            tip: 'The official server only retains records from the past six months. Please keep local records safe to prevent loss.'
        }
    },
    sync: {
        button: {
            title: 'Synchronize Records',
            tip: 'Pull records from the server and stops when it matches the latest record in the local database'
        },
        status: {
            "capture": {
                "preparing": "Preparing capture environment...",
                "certPrompt": "Please allow the certificate installation in the popup window...",
                "waiting": "Listening... please open the gacha record page in the game",
                "captured": "Request captured, synchronizing...",
                "usingCache": "Syncing with saved credentials...",
                "tokenExpired": "Saved credentials expired; restarting capture..."
            },
            "checkingUser": "Verifying user information...",
            readingPoolTypes: "Fetching pool types...",
            fetchingPool: {
                1: "Synchronizing Standard Procurement records...",
                2: "",
                3: "Synchronizing Targeted Procurement records...",
                4: "Synchronizing Military Upgrade records...",
                5: "Synchronizing Beginner Procurement records...",
                6: "Synchronizing Custom Procurement - Dolls records...",
                7: "Synchronizing Custom Procurement - Weapon records...",
                8: "Synchronizing Mystery Box records...",
                9: "Synchronizing Outfit Procurement records...",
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
            "title": "Sync Record",
            "uid": "UID",
            "uidPlaceholder": "Please enter your UID",
            "steps": "Steps",
            "step1": "The first sync asks to install the capture certificate; choose \"Yes\"",
            "step2": "When credentials are missing or rejected, the tool captures automatically: click \"Start Sync\" FIRST, then open the gacha record page in the game (make sure the UID matches the account currently logged into the game)",
            "step3": "Credentials are stored per UID in the local database and renewed automatically; sync each account with its own UID — no repeated capturing needed",
            "recapture": "Force re-capture credentials",
            "recaptureHint": "Expired credentials are re-captured automatically — usually no need to check this. Check it if sync results stay wrong (e.g. always \"no new records\") to force a credential refresh",
            "tokenSaved": "Credentials saved locally ({server}); this sync will use them directly",
            "tokenMissing": "No local credentials yet; this sync will capture automatically",
            "cancel": "Cancel",
            "startSync": "Start Sync",
            "syncing": "Syncing...",
            "cancelling": "Cancelling...",
            "uidRequired": "UID cannot be empty",
            "syncError": "Sync Error"
        },
        error: {
            "timeout": "Timed out: no gacha request captured. Make sure the game is running and open the gacha record page, then try again",
            "certDeclined": "Certificate installation was declined; sync cannot continue",
            "certInstall": "Failed to install the capture certificate",
            "alreadyRunning": "A sync task is already running",
            "startFailed": "Failed to start the capture service",
            "proxyFailed": "Failed to temporarily change the system proxy",
            "unsupported": "Unable to determine the server for this gacha API",
            "gameLog": "Game log not found; launch the game once before syncing",
            "token": "The credentials were rejected by the server; re-capture and try again"
        }
    },
    import: {
        button: {
            title: "Import Records"
        },
        loading: "Importing and merging...",
        dialog: {
            title: "Import Records",
            uid: "UID",
            uidPlaceholder: "Please enter your UID",
            server: "Server",
            file: "Record File",
            filePlaceholder: "Please select the record file to import",
            fileSelected: "File selected",
            browse: "Browse",
            tips: "This option only imports records from other gacha tracking sources (currently GFL2 HELP); it cannot fetch new records — use \"Sync Records\" for that. Please do not select unrelated files to avoid data corruption.",
            cancel: "Cancel",
            startImport: "Start Import",
            importing: "Importing...",
            uidRequired: "UID is required",
            fileRequired: "Please select an import file",
            importError: "Import error",
            invalidJson: "Invalid file format. Please select the correct record file"
        },
        result: {
            success: {
                title: "{server} {uid} imported successfully",
                changed: "{poolType}: {successCount} merged successfully, {failCount} failed",
                unchanged: "No new data"
            }
        }
    },
    version: {
        checkUpdate: 'Check for Updates',
        update: {
            notify: 'Update Available',
            changelog: "What's New",
            latest: 'Already the latest version.',
            confirm: 'Update Now',
            cancel: 'Not Now',
            downloading: "Downloading Update",
            installing: "Installing update"
        },
    },
    theme: {
        change: "Change theme",
        custom: "Custom Theme",
        from: "Start color",
        to: "End color",
        preview: "Preview",
        popular: "Popular gradients",
        apply: "Apply",
        cancel: "Cancel"
    },
    user: {
        change: "Switch User",
        deleteTitle: "Delete User",
        deleteHint: "Delete this user and all their gacha records?",
        confirmBtn: "Confirm",
        cancelBtn: "Cancel",
        deleteSuccess: "Deleted"
    },
    language: {
        change: "Change Language"
    }
}