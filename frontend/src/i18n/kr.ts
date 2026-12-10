export default {
    window: {
        title: 'ElmoBeacon'
    },
    github: {
        title: 'GitHub 저장소 보기',
        error: '저장소 접근 실패'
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
            1: '일반 발주',
            3: '지정 발주',
            4: '군비 강화',
            5: '시작 발주',
            6: '선택 발주·인형',
            7: '선택 발주·군비',
            8: '미스터리 박스',
            9: '신규 의상 발주'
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
                preparing: "캡처 환경을 준비하는 중...",
                certPrompt: "팝업에서 인증서 설치를 허용해 주세요...",
                waiting: "대기 중... 게임에서 가챠 기록 페이지를 열어 주세요",
                captured: "요청을 수집했습니다. 동기화 중...",
                usingCache: "저장된 인증 정보로 동기화 중...",
                tokenExpired: "저장된 인증 정보가 만료되었습니다. 캡처를 다시 시작합니다..."
            },
            checkingUser: "사용자 정보 확인 중...",
            readingPoolTypes: "카드풀 유형 불러오는 중...",
            fetchingPool: {
                1: "일반 발주 기록 동기화 중...",
                2: "",
                3: "지정 발주 기록 동기화 중...",
                4: "군비 강화 기록 동기화 중...",
                5: "시작 발주 기록 동기화 중...",
                6: "선택 발주·인형 기록 동기화 중...",
                7: "선택 발주·군비 기록 동기화 중...",
                8: "미스터리 박스 기록 동기화 중...",
                9: "신규 의상 발주 기록 동기화 중...",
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
            title: "기록 동기화",
            uid: "UID",
            uidPlaceholder: "UID를 입력하세요",
            steps: "단계",
            step1: "첫 동기화에서는 캡처 인증서 설치 확인창이 나타나므로 \"예\"를 선택하세요",
            step2: "인증 정보가 없거나 거부되면 자동으로 캡처합니다: 먼저 \"동기화 시작\"을 클릭한 다음 게임에서 가챠 기록 페이지를 열어 주세요 (UID는 현재 로그인된 계정을 입력)",
            step3: "인증 정보는 UID 단위로 로컬 DB에 저장되고 자동 갱신됩니다. 계정마다 각각의 UID로 동기화하면 반복 캡처가 필요 없습니다",
            recapture: "인증 정보 강제 재수집",
            recaptureHint: "만료 시 자동 재수집되므로 기본적으로 체크할 필요가 없습니다. 동기화 결과가 계속 이상하면(항상 '없음' 표시 등) 체크하여 인증 정보를 강제로 갱신하세요",
            tokenSaved: "로컬에 인증 정보가 저장되어 있습니다({server}); 이번 동기화는 이를 사용합니다",
            tokenMissing: "로컬 인증 정보가 없습니다. 이번 동기화는 자동으로 캡처합니다",
            cancel: "취소",
            startSync: "동기화 시작",
            syncing: "동기화 중...",
            cancelling: "취소 중...",
            uidRequired: "UID는 필수입니다",
            syncError: "동기화 오류"
        },
        error: {
            timeout: "시간 초과: 가챠 요청을 수집하지 못했습니다. 게임이 실행 중인지 확인하고 가챠 기록 페이지를 연 후 다시 시도하세요",
            certDeclined: "인증서 설치가 거부되어 동기화를 계속할 수 없습니다",
            certInstall: "캡처 인증서 설치에 실패했습니다",
            alreadyRunning: "이미 동기화 작업이 실행 중입니다",
            startFailed: "캡처 서비스 시작에 실패했습니다",
            proxyFailed: "시스템 프록시 일시 변경에 실패했습니다",
            unsupported: "이 가챠 API의 서버를 식별할 수 없습니다",
            gameLog: "게임 로그를 찾을 수 없습니다. 먼저 게임을 한 번 실행하세요",
            token: "인증 정보가 서버에서 거부되었습니다. 다시 수집한 후 재시도하세요"
        }
    },
    import: {
        button: {
            title: "가져오기 기록"
        },
        loading: "가져와서 병합 중...",
        dialog: {
            title: "가져오기 기록",
            uid: "UID",
            uidPlaceholder: "UID를 입력하세요",
            server: "서버",
            file: "기록 파일",
            filePlaceholder: "가져올 기록 파일을 선택하세요",
            fileSelected: "파일 선택됨",
            browse: "찾아보기",
            tips: "이 옵션은 다른 가챠 통계 도구의 기록만 가져올 수 있습니다(현재는 GFL2 HELP). 새 기록은 가져올 수 없으며, 새 기록은 \"기록 동기화\"를 사용하세요. 관련 없는 파일을 선택하지 마세요.",
            cancel: "취소",
            startImport: "가져오기 시작",
            importing: "가져오는 중...",
            uidRequired: "UID는 필수입니다",
            fileRequired: "가져올 파일을 선택하세요",
            importError: "가져오기 오류",
            invalidJson: "파일 형식이 올바르지 않습니다. 올바른 기록 파일을 선택하세요"
        },
        result: {
            success: {
                title: "{server} {uid} 가져오기 성공",
                changed: "{poolType}: 병합 성공 {successCount}건, 실패 {failCount}건",
                unchanged: "새 데이터 없음"
            }
        }
    },
    theme: {
        change: "테마 변경",
        custom: "사용자 정의 테마",
        from: "시작 색상",
        to: "종료 색상",
        preview: "미리보기",
        popular: "인기 그라데이션",
        apply: "적용",
        cancel: "취소"
    },
    user: {
        change: "사용자 전환",
        deleteTitle: "사용자 삭제",
        deleteHint: "이 사용자와 모든 가챠 기록을 삭제하시겠습니까?",
        confirmBtn: "확인",
        cancelBtn: "취소",
        deleteSuccess: "삭제됨"
    },
    language: {
        change: "언어 변경"
    }
}