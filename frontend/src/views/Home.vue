<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from "vue";
import {
  CheckCircle2,
  AlertCircle,
  AlertTriangle,
  Loader2,
  RotateCcw,
  Trash2,
  Wand2,
} from "lucide-vue-next";
import { cursorApi, subscribeInstallerEvents } from "../api/cursor";
import type { InstallStatus, ProgressEvent, SystemInfo } from "../types/cursor";

const systemInfo = ref<SystemInfo | null>(null);
const installStatus = ref<InstallStatus | null>(null);
const cursorSize = ref<number>(32);

const busy = ref(false);
const activeAction = ref<"apply" | "restore" | "uninstall" | null>(null);
const confirmUninstall = ref(false);
const progress = ref<ProgressEvent | null>(null);
const feedback = ref<{
  type: "success" | "error" | "warning";
  message: string;
} | null>(null);

let unsubscribeEvents: (() => void) | null = null;

const statusBadge = computed(() => {
  if (!installStatus.value) {
    return { text: "检测中...", cls: "bg-stone-100 text-stone-500" };
  }
  if (installStatus.value.isActive) {
    return {
      text: "使用中",
      cls: "bg-emerald-50 text-emerald-700 border border-emerald-200",
    };
  }
  if (installStatus.value.schemeRegistered) {
    return {
      text: "已安装（未启用）",
      cls: "bg-amber-50 text-amber-800 border border-amber-200",
    };
  }
  return {
    text: "未安装",
    cls: "bg-stone-100 text-stone-600 border border-stone-200",
  };
});

const envHint = computed(() => {
  if (!systemInfo.value) return "正在检测系统环境...";
  if (!systemInfo.value.isWindows1011)
    return `${systemInfo.value.osName}（非 Windows 10/11）`;
  if (!systemInfo.value.hasWriteAccess) return "当前用户目录无写入权限";
  const current = installStatus.value?.currentSchemeName || "Windows 默认";
  return `${systemInfo.value.osName} · 当前方案: ${current}`;
});

async function refreshAll() {
  try {
    const [sysRes, statusRes] = await Promise.all([
      cursorApi.getSystemInfo(),
      cursorApi.getInstallStatus(),
    ]);
    if (sysRes.success) systemInfo.value = sysRes.data;
    if (statusRes.success) {
      installStatus.value = statusRes.data;
      if (statusRes.data.cursorBaseSize >= 32) {
        cursorSize.value = statusRes.data.cursorBaseSize;
      }
    }
  } catch (err) {
    feedback.value = {
      type: "error",
      message: err instanceof Error ? err.message : String(err),
    };
  }
}

async function handleApply(overwriteConflicts: boolean) {
  busy.value = true;
  activeAction.value = "apply";
  confirmUninstall.value = false;
  feedback.value = null;
  try {
    const res = overwriteConflicts
      ? await cursorApi.applyWithOverwrite(true)
      : await cursorApi.applyCursorTheme();
    if (!res.success) {
      feedback.value = { type: "error", message: res.message };
    } else {
      feedback.value = {
        type: res.data.warnings?.length ? "warning" : "success",
        message: res.message,
      };
    }
  } catch (err) {
    feedback.value = {
      type: "error",
      message: err instanceof Error ? err.message : String(err),
    };
  } finally {
    busy.value = false;
    activeAction.value = null;
    await refreshAll();
  }
}

async function handleRestore() {
  busy.value = true;
  activeAction.value = "restore";
  confirmUninstall.value = false;
  feedback.value = null;
  progress.value = null;
  try {
    const res = await cursorApi.restoreDefaultCursor();
    if (!res.success) {
      feedback.value = { type: "error", message: res.message };
    } else {
      feedback.value = {
        type: "success",
        message: res.data.usedBackup
          ? `已恢复安装前方案（${res.data.schemeName}）`
          : `已恢复为系统默认方案（${res.data.schemeName}）`,
      };
    }
  } catch (err) {
    feedback.value = {
      type: "error",
      message: err instanceof Error ? err.message : String(err),
    };
  } finally {
    busy.value = false;
    activeAction.value = null;
    await refreshAll();
  }
}

async function handleUninstall() {
  if (!confirmUninstall.value) {
    confirmUninstall.value = true;
    return;
  }
  confirmUninstall.value = false;
  busy.value = true;
  activeAction.value = "uninstall";
  feedback.value = null;
  progress.value = null;
  try {
    const res = await cursorApi.uninstallCursorTheme();
    if (!res.success) {
      feedback.value = { type: "error", message: res.message };
    } else {
      feedback.value = {
        type: res.data.warnings?.length ? "warning" : "success",
        message: res.message,
      };
    }
  } catch (err) {
    feedback.value = {
      type: "error",
      message: err instanceof Error ? err.message : String(err),
    };
  } finally {
    busy.value = false;
    activeAction.value = null;
    await refreshAll();
  }
}

async function handleCursorSizeChange(newSize: number) {
  cursorSize.value = newSize;
  busy.value = true;
  feedback.value = null;
  try {
    const res = await cursorApi.setCursorSize(newSize);
    if (!res.success) {
      feedback.value = { type: "error", message: res.message };
    } else {
      feedback.value = { type: "success", message: res.message };
    }
  } catch (err) {
    feedback.value = {
      type: "error",
      message: err instanceof Error ? err.message : String(err),
    };
  } finally {
    busy.value = false;
    await refreshAll();
  }
}

onMounted(async () => {
  unsubscribeEvents = subscribeInstallerEvents({
    onStarted: (ev) => {
      progress.value = ev;
    },
    onProgress: (ev) => {
      progress.value = ev;
    },
    onFailed: (ev) => {
      progress.value = ev;
    },
  });
  await refreshAll();
});

onUnmounted(() => {
  if (unsubscribeEvents) unsubscribeEvents();
});
</script>

<template>
  <div class="flex min-h-screen items-center justify-center bg-[#fafaf9] p-5">
    <main
      class="w-full max-w-[560px] rounded-2xl border border-stone-200/80 bg-white p-6 shadow-sm space-y-5"
    >
      <!-- Header & Essential Status -->
      <header class="flex items-start justify-between gap-3">
        <div>
          <h1 class="text-lg font-semibold tracking-tight text-stone-900">
            奶龙鼠标主题安装器(By 阳哥)
          </h1>
          <p class="mt-0.5 text-xs text-stone-500">
            {{ envHint }}
          </p>
        </div>
        <span
          class="shrink-0 rounded-full px-2.5 py-1 text-xs font-medium"
          :class="statusBadge.cls"
        >
          {{ statusBadge.text }}
        </span>
      </header>

      <!-- Cursor Size Slider -->
      <div
        class="rounded-xl border border-stone-200/70 bg-stone-50/60 px-3.5 py-2.5 space-y-1.5"
      >
        <div class="flex items-center justify-between text-xs">
          <span class="font-medium text-stone-700">鼠标大小</span>
          <div class="flex items-center gap-2">
            <span class="font-mono text-stone-600">{{ cursorSize }} px</span>
            <button
              v-if="cursorSize !== 32"
              type="button"
              class="text-[11px] font-medium text-amber-700 hover:text-amber-900 disabled:opacity-50"
              :disabled="busy"
              @click="handleCursorSizeChange(32)"
            >
              默认 32px
            </button>
          </div>
        </div>
        <input
          v-model.number="cursorSize"
          type="range"
          min="32"
          max="128"
          step="16"
          :disabled="busy"
          class="h-1.5 w-full cursor-pointer appearance-none rounded-full bg-stone-200 accent-amber-400 disabled:cursor-not-allowed disabled:opacity-60"
          @change="handleCursorSizeChange(cursorSize)"
        />
        <div class="flex justify-between text-[10px] font-mono text-stone-400">
          <span>32</span>
          <span>64</span>
          <span>96</span>
          <span>128</span>
        </div>
      </div>

      <!-- Conflict Prompt (only shown when user-modified files are detected) -->
      <div
        v-if="
          installStatus?.conflictFiles && installStatus.conflictFiles.length > 0
        "
        class="flex items-center justify-between gap-3 rounded-xl border border-amber-200 bg-amber-50/70 px-3.5 py-2.5 text-xs text-amber-900"
      >
        <span class="truncate">
          检测到
          {{ installStatus.conflictFiles.length }}
          个指针文件被自定义，已自动保留
        </span>
        <button
          type="button"
          class="shrink-0 rounded-lg bg-amber-200/80 px-2.5 py-1 font-medium text-amber-950 transition hover:bg-amber-300 disabled:opacity-50"
          :disabled="busy"
          @click="handleApply(true)"
        >
          覆盖为原版
        </button>
      </div>

      <!-- Progress Bar (shown during/after apply) -->
      <div v-if="progress" class="space-y-1.5">
        <div class="flex items-center justify-between text-xs">
          <span :class="progress.isError ? 'text-rose-600' : 'text-stone-600'">
            {{ progress.message }}
          </span>
          <span class="font-mono text-[11px] text-stone-400">
            {{ progress.percent }}%
          </span>
        </div>
        <div class="h-1.5 w-full overflow-hidden rounded-full bg-stone-100">
          <div
            class="h-full rounded-full transition-all duration-300"
            :class="progress.isError ? 'bg-rose-500' : 'bg-amber-400'"
            :style="{
              width: `${Math.min(100, Math.max(4, progress.percent))}%`,
            }"
          />
        </div>
      </div>

      <!-- Feedback Banner -->
      <div
        v-if="feedback"
        class="flex items-center gap-2 rounded-xl border px-3.5 py-2.5 text-xs"
        :class="{
          'border-emerald-200 bg-emerald-50/70 text-emerald-800':
            feedback.type === 'success',
          'border-amber-200 bg-amber-50/70 text-amber-900':
            feedback.type === 'warning',
          'border-rose-200 bg-rose-50/70 text-rose-800':
            feedback.type === 'error',
        }"
      >
        <CheckCircle2
          v-if="feedback.type === 'success'"
          class="h-4 w-4 shrink-0 text-emerald-600"
        />
        <AlertTriangle
          v-else-if="feedback.type === 'warning'"
          class="h-4 w-4 shrink-0 text-amber-600"
        />
        <AlertCircle v-else class="h-4 w-4 shrink-0 text-rose-600" />
        <span class="font-medium">{{ feedback.message }}</span>
      </div>

      <!-- Essential Actions: Apply / Restore / Uninstall -->
      <div class="space-y-2.5 pt-1">
        <button
          type="button"
          class="w-full inline-flex items-center justify-center gap-2 rounded-xl bg-amber-300 px-4 py-2.5 text-sm font-semibold text-stone-900 transition hover:bg-amber-400 active:scale-[0.99] disabled:cursor-not-allowed disabled:opacity-60"
          :disabled="busy"
          @click="handleApply(false)"
        >
          <Loader2
            v-if="busy && activeAction === 'apply'"
            class="h-4 w-4 animate-spin"
          />
          <Wand2 v-else class="h-4 w-4" />
          <span>
            {{
              busy && activeAction === "apply"
                ? "正在应用..."
                : installStatus?.isActive
                  ? "重新应用鼠标主题"
                  : "应用鼠标主题"
            }}
          </span>
        </button>

        <div class="grid grid-cols-2 gap-2.5">
          <button
            type="button"
            class="inline-flex items-center justify-center gap-1.5 rounded-xl border border-stone-200 bg-white px-3 py-2 text-xs font-medium text-stone-700 transition hover:bg-stone-50 disabled:cursor-not-allowed disabled:opacity-50"
            :disabled="busy"
            @click="handleRestore"
          >
            <Loader2
              v-if="busy && activeAction === 'restore'"
              class="h-3.5 w-3.5 animate-spin"
            />
            <RotateCcw v-else class="h-3.5 w-3.5 text-stone-500" />
            <span>恢复</span>
          </button>

          <div class="flex gap-1.5">
            <button
              type="button"
              class="flex-1 inline-flex items-center justify-center gap-1.5 rounded-xl border px-3 py-2 text-xs font-medium transition disabled:cursor-not-allowed disabled:opacity-50"
              :class="
                confirmUninstall
                  ? 'border-rose-500 bg-rose-600 text-white hover:bg-rose-700'
                  : 'border-stone-200 bg-white text-rose-600 hover:bg-rose-50'
              "
              :disabled="busy"
              @click="handleUninstall"
            >
              <Loader2
                v-if="busy && activeAction === 'uninstall'"
                class="h-3.5 w-3.5 animate-spin"
              />
              <Trash2 v-else class="h-3.5 w-3.5" />
              <span>{{ confirmUninstall ? "确认卸载" : "卸载主题" }}</span>
            </button>

            <button
              v-if="confirmUninstall && !busy"
              type="button"
              class="rounded-xl border border-stone-200 px-2.5 py-2 text-xs text-stone-500 hover:bg-stone-50"
              @click="confirmUninstall = false"
            >
              取消
            </button>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>
