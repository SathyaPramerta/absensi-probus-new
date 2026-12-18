<script setup>
import { onBeforeUnmount, onMounted, ref } from 'vue'

const DISMISS_KEY = 'absensi_probus_pwa_dismissed_until'
const visible = ref(false)
const canInstallPrompt = ref(false)
const description = ref('Akses presensi lebih cepat dari layar utama HP.')
let deferredPrompt = null

function onBeforeInstallPrompt(e) {
  e.preventDefault()
  deferredPrompt = e
  description.value = 'Install aplikasi agar lebih cepat saat presensi.'
  canInstallPrompt.value = true
  visible.value = true
}

function onAppInstalled() {
  visible.value = false
  deferredPrompt = null
}

async function handleInstall() {
  if (!deferredPrompt) return
  deferredPrompt.prompt()
  const choice = await deferredPrompt.userChoice
  deferredPrompt = null
  if (choice?.outcome === 'accepted') {
    visible.value = false
  }
}

function handleDismiss() {
  visible.value = false
  window.localStorage.setItem(DISMISS_KEY, String(Date.now() + 7 * 24 * 60 * 60 * 1000))
}

onMounted(() => {
  const isStandalone =
    window.matchMedia('(display-mode: standalone)').matches || window.navigator.standalone === true
  const dismissedUntil = parseInt(window.localStorage.getItem(DISMISS_KEY) || '0', 10)
  if (isStandalone || Date.now() < dismissedUntil) return

  window.addEventListener('beforeinstallprompt', onBeforeInstallPrompt)
  window.addEventListener('appinstalled', onAppInstalled)

  const ua = window.navigator.userAgent
  const isIos = /iPad|iPhone|iPod/.test(ua) || (navigator.platform === 'MacIntel' && navigator.maxTouchPoints > 1)
  const isSafari = /^((?!chrome|android|crios|fxios|edgios).)*safari/i.test(ua)
  if (isIos && isSafari) {
    description.value = 'Ketuk ikon Bagikan (Share), lalu pilih "Add to Home Screen".'
    canInstallPrompt.value = false
    visible.value = true
  }
})

onBeforeUnmount(() => {
  window.removeEventListener('beforeinstallprompt', onBeforeInstallPrompt)
  window.removeEventListener('appinstalled', onAppInstalled)
})
</script>

<template>
  <div
    v-if="visible"
    class="fixed right-4 bottom-4 left-4 z-40 mx-auto max-w-md rounded-2xl border border-blue-200 bg-white/95 p-3.5 shadow-xl backdrop-blur-md"
  >
    <div class="flex items-center justify-between gap-3">
      <div class="flex min-w-0 flex-1 items-center gap-2.5">
        <img
          src="/icons/icon-192x192.png"
          alt="Absensi Probus"
          class="h-10 w-10 shrink-0 rounded-xl border border-slate-200 bg-white object-contain"
        />
        <div class="min-w-0">
          <p class="text-xs font-bold text-slate-900">Pasang Absensi Probus</p>
          <p class="mt-0.5 text-[11px] leading-snug text-slate-600">{{ description }}</p>
        </div>
      </div>
      <div class="flex shrink-0 items-center gap-1.5">
        <button
          v-if="canInstallPrompt"
          type="button"
          class="rounded-lg bg-blue-600 px-3 py-1.5 text-xs font-semibold text-white hover:bg-blue-500"
          @click="handleInstall"
        >
          Install
        </button>
        <button
          type="button"
          aria-label="Tutup"
          class="flex h-8 w-8 items-center justify-center rounded-lg border border-slate-200 bg-slate-50 text-xs text-slate-500 hover:bg-slate-100"
          @click="handleDismiss"
        >
          ✕
        </button>
      </div>
    </div>
  </div>
</template>
