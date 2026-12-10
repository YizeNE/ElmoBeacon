<script setup lang="ts">
import { SyncRecords, CancelCapture, ClearTokenCache, GetUserTokenStatus } from "../../wailsjs/go/handler/App";
import { useI18n } from "vue-i18n";
import { useUserStore } from "../store/userStore.ts";
import { usePoolStore } from "../store/poolStore.ts";
import { service } from "../../wailsjs/go/models.ts";
import { NotifyError, NotifySuccess } from "../utils/notify.ts";
import { ref, watch } from "vue";
import { EventsOn, EventsOff } from "../../wailsjs/runtime/runtime";

const { t } = useI18n()
const userStore = useUserStore()
const poolStore = usePoolStore()

// 弹窗相关状态
const dialogVisible = ref(false)
const running = ref(false)
const statusText = ref('')
const formData = ref({
  uid: '',
  recapture: false
})
const tokenStatus = ref<service.UserTokenStatus | null>(null)

// 查询本地凭证状态（与后端同步时的判断一致）
const refreshTokenStatus = async () => {
  const uid = parseInt(formData.value.uid)
  if (!uid || Number.isNaN(uid)) {
    tokenStatus.value = null
    return
  }
  try {
    tokenStatus.value = await GetUserTokenStatus(uid)
  } catch {
    tokenStatus.value = null
  }
}

// UID 变化时防抖刷新凭证状态
let statusTimer: ReturnType<typeof setTimeout> | undefined
watch(() => formData.value.uid, () => {
  clearTimeout(statusTimer)
  statusTimer = setTimeout(refreshTokenStatus, 300)
})

// 同步处理函数
const handleSyncResult = (res: service.SyncResult) => {
  NotifySuccess(
    t('sync.result.success.title', { server: t(`server.${res.Server}`), uid: res.Uid }),
    res.DiffList ? res.DiffList.map(diff => {
      return t('sync.result.success.changed', { poolType: t(`gacha.type.${diff.PoolType}`), count: diff.Count })
    }).join("<br/>") : t('sync.result.success.unchanged')
  )
}

// 将后端稳定的错误码翻译为本地化文案
const mapError = (err: unknown): string => {
  const code = String(err)
  const errorMap: Record<string, string> = {
    'capture.timeout': t('sync.error.timeout'),
    'capture.cert.declined': t('sync.error.certDeclined'),
    'capture.cert.install': t('sync.error.certInstall'),
    'capture.running': t('sync.error.alreadyRunning'),
    'capture.start': t('sync.error.startFailed'),
    'capture.proxy': t('sync.error.proxyFailed'),
    'capture.unsupported': t('sync.error.unsupported'),
    'capture.gamelog': t('sync.error.gameLog'),
    'capture.token': t('sync.error.token'),
  }
  return errorMap[code] ?? code
}

// 打开同步弹窗
const syncRecords = () => {
  // 设置默认UID：如果有当前用户则显示其UID，否则为空
  if (userStore.userId && userStore.userList) {
    const currentUser = userStore.userList.find(u => u.id === userStore.userId);
    if (currentUser) {
      formData.value.uid = currentUser.uid.toString();
    } else {
      formData.value.uid = '';
    }
  }
  formData.value.recapture = false
  dialogVisible.value = true
  refreshTokenStatus()
}

// 提交同步：启动内置抓包，等待游戏发起抽卡请求后自动同步
const handleSubmit = async () => {
  if (!formData.value.uid) {
    NotifyError(t('sync.dialog.syncError'), t('sync.dialog.uidRequired'))
    return
  }

  running.value = true
  statusText.value = t('sync.status.capture.preparing')

  // 勾选了“强制重新抓取凭证”时先清除本地缓存
  if (formData.value.recapture) {
    try {
      await ClearTokenCache()
      await refreshTokenStatus()
    } catch (err) {
      NotifyError(t('sync.dialog.syncError'), String(err))
      running.value = false
      return
    }
  }

  // 监听后端同步/抓包状态事件
  EventsOn("sync:status", (statusKey: string) => {
    const text = t(statusKey)
    if (text) {
      statusText.value = text
    }
  })

  try {
    const syncResult = await SyncRecords(parseInt(formData.value.uid))
    handleSyncResult(syncResult)
    refreshTokenStatus()   // 同步后凭证状态可能已变化（新抓取/被清除）

    // 处理用户切换逻辑
    if (syncResult.Id === userStore.userId) {
      // 相同用户，只刷新池子信息
      await poolStore.updatePoolInfo()
    } else {
      // 不同用户，切换用户并刷新用户列表
      await userStore.updateUserList()
      // 找到对应用户并切换
      const targetUser = userStore.userList.find(u => u.uid === syncResult.Uid)
      if (targetUser) {
        await userStore.updateUserId(targetUser.id)
      }
      await poolStore.updatePoolInfo()
    }

    dialogVisible.value = false
  } catch (err) {
    if (String(err) === 'capture.cancelled') {
      // 用户主动取消，静默关闭弹窗
      dialogVisible.value = false
    } else {
      NotifyError(t('sync.dialog.syncError'), mapError(err))
    }
  } finally {
    EventsOff("sync:status")   // 取消监听
    running.value = false
    statusText.value = ''
  }
}

// 取消：抓包等待中则请求后端取消，否则直接关闭弹窗
const handleCancel = async () => {
  if (running.value) {
    statusText.value = t('sync.dialog.cancelling')
    try {
      await CancelCapture()
    } catch {
      // 忽略取消失败，等待同步流程自行结束
    }
    return
  }
  dialogVisible.value = false
}
</script>

<template>
  <div v-if="dialogVisible" class="fixed inset-0 z-50 flex items-center justify-center">
    <!-- 遮罩层 -->
    <div class="absolute inset-0 bg-black/60 backdrop-blur-sm" @click="!running && (dialogVisible = false)"></div>

    <!-- 弹窗主体 -->
    <div
      class="relative bg-white/10 backdrop-blur-xl rounded-xl shadow-2xl w-full max-w-md mx-4 overflow-hidden border border-white/15">

      <!-- 头部 -->
      <div class="px-6 py-4 transition-colors duration-500"
        :style="{ background: `linear-gradient(to right, var(--theme-from), var(--theme-to))` }">
        <h2 class="text-white text-lg font-semibold">{{ $t('sync.dialog.title') }}</h2>
      </div>

      <!-- 内容区 -->
      <div class="p-6 space-y-5">
        <!-- UID输入 -->
        <div>
          <label class="block text-gray-200 text-sm font-medium mb-2">{{ $t('sync.dialog.uid') }}</label>
          <input v-model="formData.uid" type="text" inputmode="numeric" pattern="[0-9]*"
            :placeholder="$t('sync.dialog.uidPlaceholder')"
            class="w-full px-4 py-3 bg-white/10 border border-white/20 rounded-lg text-white placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-[var(--theme-to)] focus:border-transparent transition-colors"
            :disabled="running" />
        </div>

        <!-- 本地凭证状态 -->
        <div v-if="tokenStatus" class="flex items-center gap-2.5 text-sm rounded-lg px-4 py-3"
          :class="tokenStatus.hasToken ? 'bg-green-500/10' : 'bg-amber-500/10'">
          <span class="w-2.5 h-2.5 rounded-full flex-shrink-0"
            :class="tokenStatus.hasToken ? 'bg-green-400' : 'bg-amber-400'"></span>
          <p class="text-gray-300 leading-relaxed">
            {{ tokenStatus.hasToken
              ? $t('sync.dialog.tokenSaved', { server: $t(`server.${tokenStatus.server}`) })
              : $t('sync.dialog.tokenMissing') }}
          </p>
        </div>

        <!-- 操作步骤 -->
        <div class="bg-white/10 border-l-4 border-[var(--theme-to)] p-4 rounded">
          <p class="text-gray-200 text-sm font-medium mb-2">{{ $t('sync.dialog.steps') }}</p>
          <ol class="text-gray-300 text-sm space-y-1.5 list-decimal list-inside">
            <li>{{ $t('sync.dialog.step1') }}</li>
            <li>{{ $t('sync.dialog.step2') }}</li>
            <li>{{ $t('sync.dialog.step3') }}</li>
          </ol>
        </div>

        <!-- 强制重新抓取 -->
        <div class="space-y-1.5">
          <label class="flex items-center gap-2 text-gray-300 text-sm cursor-pointer select-none"
            :class="running ? 'opacity-50 pointer-events-none' : ''">
            <input type="checkbox" v-model="formData.recapture"
              class="w-4 h-4 rounded accent-[var(--theme-to)] cursor-pointer" />
            <span>{{ $t('sync.dialog.recapture') }}</span>
          </label>
          <p class="text-gray-400 text-xs leading-relaxed pl-6">{{ $t('sync.dialog.recaptureHint') }}</p>
        </div>

        <!-- 抓包状态 -->
        <div v-if="running" class="flex items-center gap-3 bg-white/10 rounded-lg px-4 py-3">
          <span class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin flex-shrink-0"></span>
          <p class="text-gray-200 text-sm leading-relaxed">{{ statusText }}</p>
        </div>
      </div>

      <!-- 底部按钮 -->
      <div class="px-6 py-4 bg-white/5 border-t border-white/10 flex justify-end gap-3">
        <button @click="handleCancel"
          class="px-6 py-2.5 border border-white/20 text-gray-200 hover:text-white hover:bg-white/10 disabled:bg-white/10 disabled:text-gray-500 rounded-lg transition-colors">
          {{ $t('sync.dialog.cancel') }}
        </button>

        <!-- 提交按钮 -->
        <button @click="handleSubmit" :disabled="running"
          class="px-6 py-2.5 text-white rounded-lg transition-all flex items-center gap-2 shadow-lg border border-white/20 disabled:opacity-50 disabled:cursor-not-allowed"
          :style="{ background: `linear-gradient(to right, var(--theme-from), var(--theme-to))` }">
          <span v-if="running" class="w-4 h-4 border-2 border-white/30 border-t-white rounded-full animate-spin"></span>
          <span>{{ running ? $t('sync.dialog.syncing') : $t('sync.dialog.startSync') }}</span>
        </button>
      </div>
    </div>
  </div>

  <el-tooltip :content="$t('sync.button.title')" placement="bottom">
  <button 
    @click="syncRecords" 
    :disabled="running"
    class="p-1.5 rounded-full text-white/80 hover:text-white hover:bg-white/10 transition-colors"
    style="--wails-draggable:no-drag"
  >
    <i-mdi-cloud-sync class="h-6 w-6" />
  </button>
</el-tooltip>
</template>

<style scoped>
/* 隐藏数字输入框的加减按钮 */
input::-webkit-outer-spin-button,
input::-webkit-inner-spin-button {
  -webkit-appearance: none;
  margin: 0;
}
</style>
