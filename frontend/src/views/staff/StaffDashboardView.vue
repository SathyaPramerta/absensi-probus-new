<script setup>
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import StaffLayout from '@/layouts/StaffLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()

const loading = ref(true)
const submitting = ref(false)
const dashboard = ref(null)
const errorMessage = ref('')
const successMessage = ref('')

// Live WITA Clock
const clockTime = ref('--:--:--')
const clockDate = ref('Memuat tanggal...')
let clockTimer = null
let cooldownTimer = null
const cooldownRemaining = ref(0)

// Browser Geolocation state
const gpsState = ref({
  status: 'loading',
  title: 'Memeriksa lokasi GPS...',
  desc: 'Mohon izinkan akses lokasi pada browser Anda.',
  lat: null,
  lng: null,
  accuracy: null,
})

// Modals
const showEarlyCheckoutModal = ref(false)
const earlyNote = ref('')
const earlyNoteError = ref('')
const showReminderModal = ref(false)
const medalData = ref(null)
const confettiCanvasRef = ref(null)
const medalAnimKey = ref(0)
let confettiAnimId = null

const reasonBadges = {
  sakit: 'bg-rose-50 text-rose-700 border-rose-200',
  cuti: 'bg-amber-50 text-amber-700 border-amber-200',
  izin: 'bg-purple-50 text-purple-700 border-purple-200',
  tukar_ph: 'bg-blue-50 text-blue-700 border-blue-200',
  on_duty: 'bg-teal-50 text-teal-700 border-teal-200',
  off: 'bg-slate-100 text-slate-700 border-slate-200',
  lainnya: 'bg-orange-50 text-orange-700 border-orange-200',
}

const MEDAL_CONFIGS = {
  1: {
    rankLabel: 'Peringkat #1',
    title: 'Presensi Pertama Hari Ini!',
    desc: 'Luar biasa! Kamu menjadi staf pertama yang melakukan presensi masuk hari ini.',
    pillBg: 'rgba(245, 158, 11, 0.14)',
    pillBorder: 'rgba(245, 158, 11, 0.45)',
    pillText: '#b45309',
    haloColor: 'radial-gradient(circle, rgba(251,191,36,0.55) 0%, rgba(245,158,11,0.12) 60%, transparent 75%)',
    confetti: ['#fbbf24', '#f59e0b', '#fef08a', '#3b82f6', '#10b981'],
    palette: {
      rimLight: '#fef08a',
      rimMid: '#f59e0b',
      rimDark: '#92400e',
      faceLight: '#fde047',
      faceMid: '#eab308',
      faceDark: '#a16207',
      innerRing: '#b45309',
      numLight: '#fffbeb',
      numShadow: '#78350f',
      ribbonMain: '#2563eb',
      ribbonDark: '#1d4ed8',
      ribbonStripe: '#fbbf24',
      sparkle: '#fde047',
      crown: true,
    },
  },
  2: {
    rankLabel: 'Peringkat #2',
    title: 'Presensi Kedua Hari Ini!',
    desc: 'Keren sekali! Kamu berhasil menempati posisi 2 besar kedatangan tercepat hari ini.',
    pillBg: 'rgba(148, 163, 184, 0.18)',
    pillBorder: 'rgba(148, 163, 184, 0.5)',
    pillText: '#475569',
    haloColor: 'radial-gradient(circle, rgba(203,213,225,0.55) 0%, rgba(148,163,184,0.12) 60%, transparent 75%)',
    confetti: ['#e2e8f0', '#94a3b8', '#cbd5e1', '#38bdf8', '#60a5fa'],
    palette: {
      rimLight: '#f8fafc',
      rimMid: '#cbd5e1',
      rimDark: '#475569',
      faceLight: '#f1f5f9',
      faceMid: '#94a3b8',
      faceDark: '#475569',
      innerRing: '#64748b',
      numLight: '#ffffff',
      numShadow: '#334155',
      ribbonMain: '#0284c7',
      ribbonDark: '#0369a1',
      ribbonStripe: '#e2e8f0',
      sparkle: '#e2e8f0',
      crown: false,
    },
  },
  3: {
    rankLabel: 'Peringkat #3',
    title: 'Presensi Ketiga Hari Ini!',
    desc: 'Mantap! Kamu berhasil masuk jajaran 3 besar staf yang presensi paling awal.',
    pillBg: 'rgba(217, 119, 6, 0.15)',
    pillBorder: 'rgba(180, 83, 9, 0.45)',
    pillText: '#9a3412',
    haloColor: 'radial-gradient(circle, rgba(251,146,60,0.5) 0%, rgba(180,83,9,0.12) 60%, transparent 75%)',
    confetti: ['#fb923c', '#d97706', '#fdba74', '#14b8a6', '#f59e0b'],
    palette: {
      rimLight: '#fed7aa',
      rimMid: '#ea580c',
      rimDark: '#7c2d12',
      faceLight: '#fdba74',
      faceMid: '#c2410c',
      faceDark: '#7c2d12',
      innerRing: '#9a3412',
      numLight: '#fff7ed',
      numShadow: '#431407',
      ribbonMain: '#0f766e',
      ribbonDark: '#115e59',
      ribbonStripe: '#fdba74',
      sparkle: '#fdba74',
      crown: false,
    },
  },
}

const activeMedalConfig = computed(() => {
  const r = Number(medalData.value?.rank || 0)
  return MEDAL_CONFIGS[r] || null
})

const canSubmitPresensi = computed(() => {
  if (!dashboard.value) return false
  if (dashboard.value.absence_record) return false
  if (dashboard.value.is_wfh_mode && dashboard.value.time_restricted) return false
  if (cooldownRemaining.value > 0) return false
  if (submitting.value) return false
  if (dashboard.value.bypass_gps) return true
  return gpsState.value.status === 'ok' && gpsState.value.lat !== null && gpsState.value.lng !== null
})

const cooldownText = computed(() => {
  const sec = cooldownRemaining.value
  const minutes = Math.floor(sec / 60)
  const seconds = sec % 60
  if (minutes > 0) {
    return `${minutes} menit ${String(seconds).padStart(2, '0')} detik`
  }
  return `${seconds} detik`
})

const absenceCardTheme = computed(() => {
  const rawNote = (dashboard.value?.absence_record?.note || '').toLowerCase()
  const title = (dashboard.value?.absence_record?.title || '').toLowerCase()
  if (rawNote.includes('on duty') || title.includes('dinas')) {
    return { bg: 'bg-blue-50', border: 'border-blue-100', iconBg: 'bg-blue-100', iconColor: 'text-blue-600', badgeColor: 'text-blue-600', titleColor: 'text-blue-900', noteBorder: 'border-blue-100/50' }
  }
  if (rawNote.includes('tukar ph') || title.includes('tukar')) {
    return { bg: 'bg-indigo-50', border: 'border-indigo-100', iconBg: 'bg-indigo-100', iconColor: 'text-indigo-600', badgeColor: 'text-indigo-600', titleColor: 'text-indigo-900', noteBorder: 'border-indigo-100/50' }
  }
  if (rawNote.includes('public holiday') || title.includes('libur nasional')) {
    return { bg: 'bg-sky-50', border: 'border-sky-100', iconBg: 'bg-sky-100', iconColor: 'text-sky-600', badgeColor: 'text-sky-600', titleColor: 'text-sky-900', noteBorder: 'border-sky-100/50' }
  }
  if (rawNote.includes('cuti') || title.includes('cuti')) {
    return { bg: 'bg-cyan-50', border: 'border-cyan-100', iconBg: 'bg-cyan-100', iconColor: 'text-cyan-600', badgeColor: 'text-cyan-600', titleColor: 'text-cyan-900', noteBorder: 'border-cyan-100/50' }
  }
  if (rawNote.includes('sakit') || rawNote.includes('izin') || title.includes('sakit') || title.includes('izin')) {
    return { bg: 'bg-amber-50', border: 'border-amber-100', iconBg: 'bg-amber-100', iconColor: 'text-amber-600', badgeColor: 'text-amber-600', titleColor: 'text-amber-900', noteBorder: 'border-amber-100/50' }
  }
  return { bg: 'bg-rose-50', border: 'border-rose-100', iconBg: 'bg-rose-100', iconColor: 'text-rose-600', badgeColor: 'text-rose-600', titleColor: 'text-rose-800', noteBorder: 'border-rose-100/50' }
})

function updateClock() {
  const now = new Date()
  clockTime.value = new Intl.DateTimeFormat('id-ID', {
    timeZone: 'Asia/Makassar',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
    hour12: false,
  })
    .format(now)
    .replaceAll('.', ':')

  clockDate.value = new Intl.DateTimeFormat('id-ID', {
    timeZone: 'Asia/Makassar',
    weekday: 'long',
    day: 'numeric',
    month: 'long',
    year: 'numeric',
  }).format(now)
}

function haversineMeters(lat1, lng1, lat2, lng2) {
  const R = 6371000
  const dLat = ((lat2 - lat1) * Math.PI) / 180
  const dLng = ((lng2 - lng1) * Math.PI) / 180
  const a =
    Math.sin(dLat / 2) ** 2 +
    Math.cos((lat1 * Math.PI) / 180) *
      Math.cos((lat2 * Math.PI) / 180) *
      Math.sin(dLng / 2) ** 2
  return R * 2 * Math.atan2(Math.sqrt(a), Math.sqrt(Math.max(0, 1 - a)))
}

function detectGPS() {
  if (!dashboard.value || dashboard.value.bypass_gps || dashboard.value.absence_record) {
    return
  }

  if (!navigator.geolocation) {
    gpsState.value = {
      status: 'error',
      title: 'GPS Tidak Didukung',
      desc: 'Browser Anda tidak mendukung Geolocation.',
      lat: null,
      lng: null,
      accuracy: null,
    }
    return
  }

  gpsState.value = {
    status: 'loading',
    title: 'Memeriksa lokasi GPS...',
    desc: 'Mohon izinkan akses lokasi pada browser Anda.',
    lat: null,
    lng: null,
    accuracy: null,
  }

  navigator.geolocation.getCurrentPosition(
    (pos) => {
      const lat = pos.coords.latitude
      const lng = pos.coords.longitude
      const acc = pos.coords.accuracy
      const locs = dashboard.value?.office_locations || []

      if (locs.length === 0) {
        gpsState.value = {
          status: 'error',
          title: 'Lokasi Kantor Belum Diatur',
          desc: 'Administrator belum mengkonfigurasi titik lokasi GPS kantor.',
          lat,
          lng,
          accuracy: acc,
        }
        return
      }

      let nearest = null
      let nearestDist = Infinity
      let matched = null
      let matchedDist = Infinity

      for (const loc of locs) {
        const dist = haversineMeters(loc.latitude, loc.longitude, lat, lng)
        if (dist < nearestDist) {
          nearestDist = dist
          nearest = loc
        }
        if (dist <= loc.radius_meters && dist < matchedDist) {
          matchedDist = dist
          matched = loc
        }
      }

      const target = matched || nearest
      const maxAcc = target?.max_accuracy_meters
      if (maxAcc && maxAcc > 0 && acc > maxAcc) {
        gpsState.value = {
          status: 'low_accuracy',
          title: 'Akurasi GPS Terlalu Rendah',
          desc: `Akurasi ±${Math.round(acc)} m (maksimal ±${maxAcc} m). Klik Refresh di area terbuka.`,
          lat,
          lng,
          accuracy: acc,
        }
        return
      }

      if (!matched) {
        gpsState.value = {
          status: 'out_of_range',
          title: `Di Luar Radius ${nearest.name}`,
          desc: `Jarak ±${Math.round(nearestDist)} m (maksimal ${nearest.radius_meters} m).`,
          lat,
          lng,
          accuracy: acc,
        }
        return
      }

      gpsState.value = {
        status: 'ok',
        title: `Di Dalam Area ${matched.name}`,
        desc: `Jarak ±${Math.round(matchedDist)} m · Akurasi ±${Math.round(acc)} m`,
        lat,
        lng,
        accuracy: acc,
      }
    },
    (err) => {
      let msg = 'Gagal mendapatkan lokasi GPS.'
      if (err.code === 1) msg = 'Izin akses lokasi ditolak oleh browser.'
      else if (err.code === 2) msg = 'Sinyal lokasi tidak tersedia.'
      else if (err.code === 3) msg = 'Permintaan lokasi GPS timeout.'

      gpsState.value = {
        status: 'error',
        title: 'GPS Bermasalah',
        desc: msg,
        lat: null,
        lng: null,
        accuracy: null,
      }
    },
    { enableHighAccuracy: true, timeout: 12000, maximumAge: 0 },
  )
}

function startCooldownTimer(seconds) {
  if (cooldownTimer) clearInterval(cooldownTimer)
  cooldownRemaining.value = Math.max(0, seconds || 0)
  if (cooldownRemaining.value <= 0) return

  cooldownTimer = setInterval(() => {
    if (cooldownRemaining.value > 0) {
      cooldownRemaining.value--
    } else {
      clearInterval(cooldownTimer)
      cooldownTimer = null
    }
  }, 1000)
}

async function fetchDashboard(isInitial = false) {
  errorMessage.value = ''
  try {
    const res = await apiRequest('/staff/dashboard', { token: auth.token })
    dashboard.value = res.data
    startCooldownTimer(res.data?.cooldown_seconds || 0)

    if (isInitial && res.data?.reminder) {
      showReminderModal.value = true
    }

    if (!res.data?.bypass_gps && !res.data?.absence_record) {
      detectGPS()
    }
  } catch (err) {
    errorMessage.value = err.message || 'Gagal memuat dashboard presensi.'
  } finally {
    loading.value = false
  }
}

function handlePresensiClick() {
  if (!canSubmitPresensi.value) return
  if (dashboard.value?.needs_early_checkout_note) {
    earlyNoteError.value = ''
    earlyNote.value = dashboard.value?.approved_early_leave_today
      ? `Izin Pulang Cepat: ${dashboard.value.approved_early_leave_today.reason || 'Disetujui Leader'}`
      : ''
    showEarlyCheckoutModal.value = true
    return
  }
  submitPresensi('')
}

function submitEarlyCheckoutModal() {
  if (earlyNote.value.trim().length < 5) {
    earlyNoteError.value = 'Mohon tuliskan alasan pulang cepat minimal 5 karakter.'
    return
  }
  earlyNoteError.value = ''
  submitPresensi(earlyNote.value.trim())
}

async function submitPresensi(noteValue) {
  errorMessage.value = ''
  successMessage.value = ''
  submitting.value = true

  try {
    const body = { note: noteValue || '' }
    if (!dashboard.value?.bypass_gps) {
      body.latitude = gpsState.value.lat
      body.longitude = gpsState.value.lng
      body.accuracy = gpsState.value.accuracy
    }

    const res = await apiRequest('/staff/presensi', {
      method: 'POST',
      token: auth.token,
      body,
    })

    showEarlyCheckoutModal.value = false
    successMessage.value = res.message || 'Presensi berhasil dicatat!'

    try {
      const audio = new Audio('/terimakasih.mp3')
      audio.play().catch(() => {})
    } catch {
      // ignore autoplay block
    }

    if (res.data?.medal) {
      medalData.value = res.data.medal
    }

    await fetchDashboard(false)
  } catch (err) {
    if (err.data?.errors?.code === 'EARLY_CHECKOUT_NOTE_REQUIRED') {
      showEarlyCheckoutModal.value = true
    }
    errorMessage.value = err.message || 'Gagal mencatat presensi.'
  } finally {
    submitting.value = false
  }
}

function statusPillClass(status) {
  switch (status) {
    case 'Tepat Waktu':
      return 'bg-emerald-50 text-emerald-600 border-emerald-200'
    case 'Terlambat':
      return 'bg-rose-50 text-rose-600 border-rose-200'
    case 'Lebih Awal':
      return 'bg-amber-50 text-amber-600 border-amber-200'
    case 'Lembur':
      return 'bg-blue-50 text-blue-600 border-blue-200'
    default:
      return 'bg-slate-50 text-slate-600 border-slate-200'
  }
}

function launchMedalConfetti(colors) {
  const canvasEl = confettiCanvasRef.value
  if (!canvasEl) return
  const rect = canvasEl.getBoundingClientRect()
  if (!rect.width || !rect.height) return

  const dpr = window.devicePixelRatio || 1
  canvasEl.width = Math.max(1, Math.floor(rect.width * dpr))
  canvasEl.height = Math.max(1, Math.floor(rect.height * dpr))
  const ctx = canvasEl.getContext('2d')
  ctx.scale(dpr, dpr)

  const cx = rect.width / 2
  const cy = 104
  const particles = Array.from({ length: 42 }, (_, i) => {
    const angle = Math.random() * Math.PI * 2
    const speed = 2.2 + Math.random() * 4.5
    return {
      x: cx,
      y: cy,
      vx: Math.cos(angle) * speed,
      vy: Math.sin(angle) * speed - 2.2,
      size: 4 + Math.random() * 4.5,
      rot: Math.random() * Math.PI * 2,
      vRot: (Math.random() - 0.5) * 0.25,
      color: colors[i % colors.length],
      alpha: 1,
      shape: i % 3 === 0 ? 'circle' : 'rect',
    }
  })

  if (confettiAnimId) cancelAnimationFrame(confettiAnimId)

  function tick() {
    ctx.clearRect(0, 0, rect.width, rect.height)
    let alive = false
    for (const p of particles) {
      p.x += p.vx
      p.y += p.vy
      p.vy += 0.14
      p.vx *= 0.985
      p.rot += p.vRot
      p.alpha -= 0.013
      if (p.alpha <= 0) continue
      alive = true
      ctx.save()
      ctx.globalAlpha = Math.max(0, p.alpha)
      ctx.translate(p.x, p.y)
      ctx.rotate(p.rot)
      ctx.fillStyle = p.color
      if (p.shape === 'circle') {
        ctx.beginPath()
        ctx.arc(0, 0, p.size * 0.45, 0, Math.PI * 2)
        ctx.fill()
      } else {
        ctx.fillRect(-p.size / 2, -p.size / 3, p.size, p.size * 0.65)
      }
      ctx.restore()
    }
    if (alive) {
      confettiAnimId = requestAnimationFrame(tick)
    } else {
      confettiAnimId = null
      ctx.clearRect(0, 0, rect.width, rect.height)
    }
  }
  confettiAnimId = requestAnimationFrame(tick)
}

function replayMedal() {
  medalAnimKey.value++
  if (activeMedalConfig.value) {
    nextTick(() => launchMedalConfetti(activeMedalConfig.value.confetti))
  }
}

function closeMedalModal() {
  if (confettiAnimId) {
    cancelAnimationFrame(confettiAnimId)
    confettiAnimId = null
  }
  medalData.value = null
}

watch(medalData, (val) => {
  if (val && activeMedalConfig.value) {
    medalAnimKey.value++
    nextTick(() => requestAnimationFrame(() => launchMedalConfetti(activeMedalConfig.value.confetti)))
  }
})

onMounted(() => {
  updateClock()
  clockTimer = setInterval(updateClock, 1000)
  fetchDashboard(true)
})

onBeforeUnmount(() => {
  if (clockTimer) clearInterval(clockTimer)
  if (cooldownTimer) clearInterval(cooldownTimer)
  if (confettiAnimId) cancelAnimationFrame(confettiAnimId)
})
</script>

<template>
  <StaffLayout>
    <!-- Session Flash Messages -->
    <div
      v-if="successMessage"
      class="max-w-sm mx-auto md:max-w-7xl mb-6 p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-600 text-sm flex items-center gap-3"
    >
      <svg class="w-5 h-5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
      <span>{{ successMessage }}</span>
    </div>
    <div
      v-if="errorMessage"
      class="max-w-sm mx-auto md:max-w-7xl mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-600 text-sm flex items-center gap-3"
    >
      <svg class="w-5 h-5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
      </svg>
      <span>{{ errorMessage }}</span>
    </div>

    <!-- Welcome Section -->
    <div class="mb-6 sm:mb-8 text-center sm:text-left max-w-sm mx-auto md:max-w-7xl">
      <h1 class="text-2xl sm:text-3xl font-bold text-gray-800 mb-2 leading-tight">
        Selamat Datang, <span class="text-transparent bg-clip-text bg-linear-to-r from-blue-600 to-indigo-600">{{ auth.user?.name }}</span>! 👋
      </h1>
      <p class="text-gray-400 text-xs sm:text-sm">Berikut informasi presensi Anda hari ini.</p>

      <!-- Rekan Kerja Tidak Masuk Hari Ini -->
      <div
        v-if="dashboard?.absent_staff_today?.length"
        class="mt-4 p-3 sm:p-3.5 rounded-xl bg-white border border-gray-200/90 shadow-xs text-xs text-left"
      >
        <span class="font-semibold text-gray-500 mr-2">Tidak masuk hari ini:</span>
        <span class="inline-flex flex-wrap items-center gap-y-1.5 gap-x-1 text-gray-800 leading-normal">
          <template v-for="(staff, idx) in dashboard.absent_staff_today" :key="staff.id">
            <span class="inline-flex items-center gap-1.5">
              <span class="font-semibold text-gray-900">{{ staff.name }}</span>
              <span
                class="px-2 py-0.5 rounded-md text-[10px] sm:text-[11px] font-semibold border"
                :class="reasonBadges[staff.badge_type] || 'bg-gray-100 text-gray-700 border-gray-200'"
              >
                {{ staff.category.toLowerCase() }}
              </span>
            </span>
            <span v-if="idx < dashboard.absent_staff_today.length - 1" class="text-gray-300 mx-0.5 select-none">/</span>
          </template>
        </span>
      </div>
    </div>

    <div v-if="loading" class="max-w-sm mx-auto md:max-w-7xl bg-white border border-gray-200 rounded-2xl p-8 text-center text-sm text-gray-400 shadow-sm">
      Memuat dashboard presensi...
    </div>

    <div v-else-if="dashboard" class="max-w-sm mx-auto md:max-w-7xl grid grid-cols-1 md:grid-cols-3 gap-6 space-y-0 items-start">
      <!-- Card 1: Status Presensi Hari Ini -->
      <div class="bg-white border border-gray-200 rounded-2xl p-6 shadow-sm">
        <div class="flex items-center gap-2.5 mb-5">
          <span class="text-emerald-500">
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
            </svg>
          </span>
          <h2 class="text-sm font-bold text-gray-800">Status Presensi Hari Ini</h2>
        </div>

        <div class="space-y-4">
          <!-- Absence Record Card -->
          <div
            v-if="dashboard.absence_record"
            :class="['p-4 rounded-xl text-left border', absenceCardTheme.bg, absenceCardTheme.border]"
          >
            <div class="flex items-center gap-3 mb-2">
              <div :class="['w-10 h-10 rounded-full flex items-center justify-center border shrink-0', absenceCardTheme.iconBg, absenceCardTheme.iconColor, absenceCardTheme.border]">
                <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                </svg>
              </div>
              <div class="text-left">
                <p :class="['text-[11px] font-semibold uppercase tracking-wider', absenceCardTheme.badgeColor]">
                  {{ dashboard.absence_record.badge }}
                </p>
                <p :class="['text-sm font-bold', absenceCardTheme.titleColor]">
                  {{ dashboard.absence_record.title }}
                </p>
              </div>
            </div>
            <p class="text-xs text-gray-500 font-medium">Catatan HRD:</p>
            <p :class="['text-xs text-gray-700 bg-white/60 p-2.5 rounded-lg border mt-1 italic', absenceCardTheme.noteBorder]">
              {{ dashboard.absence_record.note }}
            </p>
          </div>

          <!-- Approved Early Leave Notice -->
          <div v-if="dashboard.approved_early_leave_today" class="p-3.5 bg-sky-50 border border-sky-200 rounded-xl text-left">
            <div class="flex items-center gap-2 mb-1">
              <span class="w-2 h-2 rounded-full bg-sky-500 animate-pulse"></span>
              <span class="text-[11px] font-bold text-sky-800 uppercase tracking-wider">Izin Pulang Cepat Disetujui</span>
            </div>
            <p class="text-xs text-sky-900 font-semibold">
              {{ dashboard.approved_early_leave_today.reason || 'Izin Pulang Lebih Awal' }}
            </p>
            <p class="text-[11px] text-sky-600 mt-1">Anda tetap dapat melakukan presensi masuk &amp; pulang seperti biasa.</p>
          </div>

          <!-- Approved Late Arrival Notice -->
          <div v-if="dashboard.approved_late_arrival_today" class="p-3.5 bg-amber-50 border border-amber-200 rounded-xl text-left">
            <div class="flex items-center gap-2 mb-1">
              <span class="w-2 h-2 rounded-full bg-amber-500 animate-pulse"></span>
              <span class="text-[11px] font-bold text-amber-800 uppercase tracking-wider">Izin Datang Terlambat Disetujui</span>
            </div>
            <p class="text-xs text-amber-900 font-semibold">
              {{ dashboard.approved_late_arrival_today.reason || 'Izin Datang Terlambat' }}
            </p>
            <p class="text-[11px] text-amber-600 mt-1">Anda tetap dapat melakukan presensi masuk &amp; pulang seperti biasa.</p>
          </div>

          <!-- Attendance Items -->
          <template v-if="dashboard.attendances?.length">
            <div
              v-for="att in dashboard.attendances"
              :key="att.id"
              class="flex items-center justify-between p-4 bg-slate-50 border border-slate-100 rounded-xl"
            >
              <div class="flex items-center gap-3">
                <div class="w-10 h-10 rounded-full bg-emerald-50 text-emerald-500 flex items-center justify-center border border-emerald-100 shrink-0">
                  <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                </div>
                <div class="text-left">
                  <p class="text-[11px] text-emerald-600 font-semibold uppercase tracking-wider">{{ att.label }}</p>
                  <p class="text-sm font-bold text-gray-800">{{ att.time }}</p>
                </div>
              </div>
              <span
                class="px-2.5 py-1 rounded-full text-[10px] font-bold border"
                :class="statusPillClass(att.status)"
              >
                {{ att.status }}
              </span>
            </div>
          </template>
          <div v-else-if="!dashboard.absence_record" class="text-center py-6 text-gray-400 text-xs italic">
            Belum ada riwayat presensi hari ini.
          </div>
        </div>
      </div>

      <!-- Card 2: Clock & Presensi Card -->
      <div class="bg-white border border-gray-200 rounded-2xl p-6 sm:p-8 text-center shadow-sm">
        <div class="inline-flex items-center justify-center w-14 h-14 rounded-full bg-blue-50 text-blue-500 mb-4 border border-blue-100 shadow-sm">
          <svg class="w-7 h-7" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
        </div>

        <p class="text-xs text-gray-400 mb-1">Waktu Saat Ini</p>

        <div class="text-5xl font-bold text-gray-800 tracking-tight mb-2">
          {{ clockTime }}
        </div>

        <p class="text-xs text-gray-500 mb-8">
          {{ clockDate }}
        </p>

        <!-- GPS, WFH, or Local Status Banner -->
        <template v-if="!dashboard.absence_record">
          <div v-if="dashboard.is_local_mode" class="mb-4 p-3 rounded-xl border border-sky-200 bg-sky-50 text-left text-xs transition-all duration-200">
            <div class="flex items-start gap-2.5">
              <span class="text-sky-600 shrink-0 mt-0.5">
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2m-2-4h.01M17 16h.01" />
                </svg>
              </span>
              <div class="min-w-0">
                <p class="font-bold text-sky-800 leading-snug">Mode Local Aktif (Bebas GPS &amp; Waktu)</p>
                <p class="text-[11px] text-sky-700 mt-0.5 leading-relaxed">
                  Validasi GPS dan pembatasan waktu jadwal dinonaktifkan. Anda dapat melakukan presensi kapan saja.
                </p>
              </div>
            </div>
          </div>

          <div v-else-if="dashboard.is_wfh_mode" class="mb-4 p-3 rounded-xl border border-indigo-200 bg-indigo-50 text-left text-xs transition-all duration-200">
            <div class="flex items-start gap-2.5">
              <span class="text-indigo-600 shrink-0 mt-0.5">
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6" />
                </svg>
              </span>
              <div class="min-w-0">
                <p class="font-bold text-indigo-800 leading-snug">Mode WFH Aktif (Berbasis Jadwal)</p>
                <p class="text-[11px] text-indigo-700 mt-0.5 leading-relaxed">
                  Validasi GPS dinonaktifkan. Presensi dibuka 15 menit sebelum masuk s/d 15 menit setelah pulang.
                </p>
              </div>
            </div>
          </div>

          <div
            v-else
            class="mb-4 p-3 rounded-xl border text-left text-xs transition-all duration-200"
            :class="{
              'border-emerald-200 bg-emerald-50': gpsState.status === 'ok',
              'border-amber-200 bg-amber-50': gpsState.status === 'low_accuracy' || gpsState.status === 'out_of_range',
              'border-rose-200 bg-rose-50': gpsState.status === 'error',
              'border-blue-200 bg-blue-50': gpsState.status === 'loading',
            }"
          >
            <div class="flex items-start justify-between gap-2">
              <div class="flex items-start gap-2.5 min-w-0">
                <span
                  class="shrink-0 mt-0.5"
                  :class="{
                    'text-emerald-600': gpsState.status === 'ok',
                    'text-amber-600': gpsState.status === 'low_accuracy' || gpsState.status === 'out_of_range',
                    'text-rose-600': gpsState.status === 'error',
                    'text-blue-600': gpsState.status === 'loading',
                  }"
                >
                  <svg v-if="gpsState.status === 'loading'" class="w-4 h-4 animate-spin" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15" />
                  </svg>
                  <svg v-else-if="gpsState.status === 'ok'" class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                  </svg>
                  <svg v-else class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                  </svg>
                </span>
                <div class="min-w-0">
                  <p
                    class="font-bold leading-snug"
                    :class="{
                      'text-emerald-800': gpsState.status === 'ok',
                      'text-amber-800': gpsState.status === 'low_accuracy' || gpsState.status === 'out_of_range',
                      'text-rose-800': gpsState.status === 'error',
                      'text-blue-800': gpsState.status === 'loading',
                    }"
                  >
                    {{ gpsState.title }}
                  </p>
                  <p
                    class="text-[11px] mt-0.5 leading-relaxed"
                    :class="{
                      'text-emerald-700': gpsState.status === 'ok',
                      'text-amber-700': gpsState.status === 'low_accuracy' || gpsState.status === 'out_of_range',
                      'text-rose-700': gpsState.status === 'error',
                      'text-blue-600': gpsState.status === 'loading',
                    }"
                  >
                    {{ gpsState.desc }}
                  </p>
                </div>
              </div>
              <button
                type="button"
                class="shrink-0 px-2.5 py-1 rounded-lg bg-white/90 hover:bg-white border border-gray-200 text-gray-700 text-[11px] font-semibold transition cursor-pointer shadow-2xs"
                title="Deteksi ulang lokasi GPS"
                @click="detectGPS"
              >
                Refresh
              </button>
            </div>
          </div>
        </template>

        <!-- Presensi Button States -->
        <button
          v-if="dashboard.absence_record"
          type="button"
          disabled
          class="w-full py-3.5 px-6 rounded-xl bg-gray-100 text-gray-400 border border-gray-200 font-semibold text-base cursor-not-allowed flex items-center justify-center gap-3"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
          </svg>
          PRESENSI DINONAKTIFKAN
        </button>

        <button
          v-else-if="dashboard.is_wfh_mode && dashboard.time_restricted"
          type="button"
          disabled
          class="w-full py-3.5 px-6 rounded-xl bg-gray-100 text-gray-400 border border-gray-200 font-semibold text-sm sm:text-base cursor-not-allowed flex items-center justify-center gap-3 uppercase"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
          </svg>
          {{ dashboard.time_restriction_reason }}
        </button>

        <div
          v-else-if="cooldownRemaining > 0"
          class="w-full py-3.5 px-6 rounded-xl bg-amber-50 border border-amber-100 text-amber-600 font-semibold text-sm flex items-center justify-center gap-2"
        >
          <svg class="w-5 h-5 shrink-0 animate-pulse" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <span>Tunggu {{ cooldownText }} untuk presensi kembali</span>
        </div>

        <button
          v-else
          type="button"
          id="btn-presensi"
          :disabled="!canSubmitPresensi"
          :class="
            canSubmitPresensi
              ? 'w-full py-3.5 px-6 rounded-xl bg-blue-600 text-white font-semibold text-base shadow-lg shadow-blue-500/20 hover:shadow-blue-500/40 hover:bg-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 focus:ring-offset-white transform hover:-translate-y-0.5 active:translate-y-0 transition-all duration-300 flex items-center justify-center gap-3 cursor-pointer'
              : 'w-full py-3.5 px-6 rounded-xl bg-gray-300 text-white font-semibold text-base cursor-not-allowed opacity-70 focus:outline-none transition-all duration-300 flex items-center justify-center gap-3'
          "
          @click="handlePresensiClick"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 11c0 3.517-1.009 6.799-2.753 9.571m-3.44-2.04l.054-.09A13.916 13.916 0 008 11a4 4 0 118 0c0 1.017-.07 2.019-.203 3m-2.118 6.844A21.88 21.88 0 0015.171 17m3.839 1.132c.645-2.266.99-4.659.99-7.132A8 8 0 008 4.07M3 15.364c.64-1.319 1-2.8 1-4.364 0-1.457.39-2.823 1.07-4" />
          </svg>
          <span v-if="submitting">Menyimpan...</span>
          <span v-else>{{ dashboard.next_action === 'checkin' ? 'PRESENSI MASUK' : 'PRESENSI PULANG' }}</span>
        </button>

        <div
          v-if="dashboard.is_wfh_mode && dashboard.wfh_window_start && dashboard.wfh_window_end"
          class="mt-3 flex items-center justify-center gap-1.5 text-xs text-gray-500 bg-slate-50 border border-slate-100 rounded-lg py-1.5 px-3"
        >
          <svg class="w-4 h-4 text-blue-500 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <span>Jam Presensi WFH: <strong>{{ dashboard.wfh_window_start }}</strong> s/d <strong>{{ dashboard.wfh_window_end }}</strong> WITA</span>
        </div>

        <div class="mt-5 flex items-start gap-2 px-2 text-left">
          <svg class="w-4 h-4 text-blue-500 shrink-0 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <p class="text-[11px] text-gray-400 leading-normal">
            <template v-if="dashboard.is_local_mode">
              Mode Local aktif: validasi GPS dan pembatasan waktu jadwal dinonaktifkan, Anda dapat melakukan presensi kapan saja.
            </template>
            <template v-else-if="dashboard.is_wfh_mode">
              Mode WFH aktif: lakukan presensi masuk &amp; pulang sesuai jadwal operasional kerja Anda.
            </template>
            <template v-else>
              Pastikan GPS perangkat aktif dan Anda berada di dalam radius lokasi kerja saat melakukan presensi.
            </template>
          </p>
        </div>
      </div>

      <!-- Card 3: Ganti PIN -->
      <router-link
        :to="{ name: 'pin.edit' }"
        class="flex items-center justify-between p-4 bg-white border border-gray-200 rounded-2xl shadow-sm hover:bg-slate-50 hover:border-gray-300 transition duration-300"
      >
        <div class="flex items-center gap-4">
          <div class="w-12 h-12 rounded-full bg-blue-50 text-blue-600 flex items-center justify-center border border-blue-100 shrink-0">
            <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
            </svg>
          </div>
          <div class="text-left">
            <h3 class="text-sm font-bold text-gray-800">Ganti PIN</h3>
            <p class="text-[11px] text-gray-400 leading-normal">Ubah PIN akun Anda secara berkala untuk keamanan akun.</p>
          </div>
        </div>
        <span class="text-gray-400">
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
          </svg>
        </span>
      </router-link>
    </div>

    <!-- Early Check-out Modal -->
    <div
      v-if="showEarlyCheckoutModal"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-md transition-all duration-300"
    >
      <div class="bg-white border border-gray-200 rounded-3xl p-6 sm:p-8 max-w-lg w-full shadow-2xl relative">
        <div class="text-center">
          <div class="inline-flex items-center justify-center w-14 h-14 rounded-full bg-amber-50 text-amber-500 mb-5 border border-amber-100 shadow-sm animate-pulse">
            <svg class="w-7 h-7" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
            </svg>
          </div>

          <h3 class="text-xl font-bold text-gray-800 mb-2 leading-snug">Konfirmasi Pulang Cepat ⚠️</h3>
          <p class="text-xs text-gray-400 mb-6 leading-relaxed">
            Anda melakukan presensi pulang sebelum jam kerja berakhir. Silakan tuliskan alasan pulang cepat Anda di bawah ini:
          </p>

          <div
            v-if="dashboard?.approved_early_leave_today"
            class="mb-4 p-3 bg-sky-50 border border-sky-200 rounded-xl text-left text-xs text-sky-800 flex items-start gap-2.5"
          >
            <svg class="w-4 h-4 text-sky-600 shrink-0 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <div>
              <span class="font-bold text-sky-900 block mb-0.5">Izin Pulang Cepat Telah Disetujui</span>
              <span>Alasan permohonan telah terisi otomatis di bawah. Anda dapat langsung mengirim atau mengeditnya.</span>
            </div>
          </div>

          <div class="mb-6">
            <p v-if="earlyNoteError" class="text-xs text-rose-500 font-semibold mb-2 text-left">{{ earlyNoteError }}</p>
            <textarea
              v-model="earlyNote"
              rows="4"
              placeholder="Tuliskan alasan Anda di sini (minimal 5 karakter)..."
              class="w-full bg-slate-50 border border-slate-200 rounded-2xl px-4 py-3 text-gray-800 text-sm focus:outline-none focus:border-blue-500 focus:ring-1 focus:ring-blue-500 resize-none transition-all duration-200"
            ></textarea>
          </div>

          <div class="flex flex-col sm:flex-row gap-3">
            <button
              type="button"
              class="w-full py-3 px-6 rounded-xl bg-gray-100 hover:bg-gray-200 text-gray-600 font-semibold text-sm transition-all duration-300 cursor-pointer"
              @click="showEarlyCheckoutModal = false"
            >
              Batal
            </button>
            <button
              type="button"
              :disabled="submitting"
              class="w-full py-3 px-6 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-semibold text-sm shadow-lg shadow-blue-500/10 hover:shadow-blue-500/20 transition-all duration-300 disabled:opacity-50 cursor-pointer"
              @click="submitEarlyCheckoutModal"
            >
              {{ submitting ? 'Menyimpan...' : 'Kirim & Absen' }}
            </button>
          </div>
        </div>
      </div>
    </div>

    <!-- Announcement / Reminder Modal -->
    <div
      v-if="showReminderModal && dashboard?.reminder && !medalData"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-md transition-all duration-300"
    >
      <div class="bg-white border border-gray-200 rounded-3xl p-6 sm:p-8 max-w-lg w-full shadow-2xl relative">
        <div class="text-center">
          <div class="inline-flex items-center justify-center w-14 h-14 rounded-full bg-blue-50 text-blue-500 mb-5 border border-blue-100 shadow-sm animate-bounce">
            <svg class="w-7 h-7" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z" />
            </svg>
          </div>
          <h3 class="text-xl font-bold text-gray-800 mb-3 leading-snug">{{ dashboard.reminder.title }}</h3>
          <div class="text-sm text-gray-600 mb-8 max-h-60 overflow-y-auto text-left bg-slate-50 border border-slate-100 rounded-2xl p-4 leading-relaxed whitespace-pre-line">
            {{ dashboard.reminder.content }}
          </div>
          <button
            type="button"
            class="w-full py-3.5 px-6 rounded-xl bg-blue-600 text-white font-semibold text-base shadow-lg shadow-blue-500/20 hover:shadow-blue-500/40 hover:bg-blue-500 transition-all duration-300 flex items-center justify-center gap-2 cursor-pointer"
            @click="showReminderModal = false"
          >
            Oke
          </button>
        </div>
      </div>
    </div>

    <!-- Top-3 Medal Celebration Modal -->
    <div
      v-if="medalData && activeMedalConfig"
      class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-900/60 backdrop-blur-md"
      role="dialog"
      aria-modal="true"
      @click.self="closeMedalModal"
    >
      <div class="medal-dialog">
        <canvas ref="confettiCanvasRef" class="medal-confetti-canvas"></canvas>

        <button type="button" class="medal-close-x" aria-label="Tutup medali" @click="closeMedalModal">
          <svg width="16" height="16" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>

        <div class="medal-stage-content">
          <div class="medal-stage-box">
            <div class="medal-anim-halo medal-halo-ring" :style="{ background: activeMedalConfig.haloColor }"></div>
            <div :key="medalAnimKey" class="medal-mount" title="Klik untuk putar ulang animasi" @click="replayMedal">
              <div class="medal-anim-drop">
                <div class="medal-anim-float">
                  <svg width="148" height="148" viewBox="0 0 148 148" fill="none" xmlns="http://www.w3.org/2000/svg">
                    <defs>
                      <linearGradient id="medalRimGrad" x1="25" y1="35" x2="125" y2="140" gradientUnits="userSpaceOnUse">
                        <stop offset="0%" :stop-color="activeMedalConfig.palette.rimLight" />
                        <stop offset="48%" :stop-color="activeMedalConfig.palette.rimMid" />
                        <stop offset="100%" :stop-color="activeMedalConfig.palette.rimDark" />
                      </linearGradient>
                      <radialGradient id="medalFaceGrad" cx="38%" cy="32%" r="72%">
                        <stop offset="0%" :stop-color="activeMedalConfig.palette.faceLight" />
                        <stop offset="55%" :stop-color="activeMedalConfig.palette.faceMid" />
                        <stop offset="100%" :stop-color="activeMedalConfig.palette.faceDark" />
                      </radialGradient>
                      <linearGradient id="medalSheenGrad" x1="0" y1="0" x2="1" y2="0">
                        <stop offset="0%" stop-color="#ffffff" stop-opacity="0" />
                        <stop offset="50%" stop-color="#ffffff" stop-opacity="0.72" />
                        <stop offset="100%" stop-color="#ffffff" stop-opacity="0" />
                      </linearGradient>
                      <clipPath id="medalClipCircle">
                        <circle cx="74" cy="92" r="40" />
                      </clipPath>
                    </defs>

                    <path class="medal-anim-sparkle-1" style="transform-origin: 24px 66px" d="M24 58 L26 64 L32 66 L26 68 L24 74 L22 68 L16 66 L22 64 Z" :fill="activeMedalConfig.palette.sparkle" />
                    <path class="medal-anim-sparkle-2" style="transform-origin: 124px 62px" d="M124 55 L125.8 60.2 L131 62 L125.8 63.8 L124 69 L122.2 63.8 L117 62 L122.2 60.2 Z" :fill="activeMedalConfig.palette.sparkle" />
                    <path class="medal-anim-sparkle-3" style="transform-origin: 122px 122px" d="M122 116 L123.5 120.5 L128 122 L123.5 123.5 L122 128 L120.5 123.5 L116 122 L120.5 120.5 Z" :fill="activeMedalConfig.palette.sparkle" />

                    <path d="M44 12 L68 12 L74 52 L54 52 Z" :fill="activeMedalConfig.palette.ribbonMain" />
                    <path d="M52 12 L59 12 L65 52 L58 52 Z" :fill="activeMedalConfig.palette.ribbonStripe" opacity="0.9" />
                    <path d="M104 12 L80 12 L74 52 L94 52 Z" :fill="activeMedalConfig.palette.ribbonDark" />
                    <path d="M96 12 L89 12 L83 52 L90 52 Z" :fill="activeMedalConfig.palette.ribbonStripe" opacity="0.75" />

                    <rect x="61" y="45" width="26" height="8" rx="3" fill="url(#medalRimGrad)" :stroke="activeMedalConfig.palette.rimDark" stroke-width="1.2" />
                    <circle cx="74" cy="53" r="5" fill="none" stroke="url(#medalRimGrad)" stroke-width="3" />

                    <path
                      v-if="activeMedalConfig.palette.crown"
                      d="M56 39 L61 29 L68 35 L74 26 L80 35 L87 29 L92 39 Z"
                      fill="url(#medalRimGrad)"
                      :stroke="activeMedalConfig.palette.rimDark"
                      stroke-width="1.3"
                      stroke-linejoin="round"
                    />

                    <ellipse cx="74" cy="138" rx="28" ry="4" fill="#000000" opacity="0.18" />
                    <circle cx="74" cy="92" r="45" fill="url(#medalRimGrad)" :stroke="activeMedalConfig.palette.rimDark" stroke-width="1.6" />
                    <circle cx="74" cy="92" r="40" fill="url(#medalFaceGrad)" />
                    <circle cx="74" cy="92" r="34.5" fill="none" :stroke="activeMedalConfig.palette.innerRing" stroke-width="1.4" stroke-dasharray="3.2 2.4" opacity="0.75" />
                    <circle cx="74" cy="92" r="31" fill="none" stroke="#ffffff" stroke-width="0.9" opacity="0.45" />

                    <text x="74" y="109" text-anchor="middle" font-family="system-ui, -apple-system, sans-serif" font-weight="800" font-size="33" :fill="activeMedalConfig.palette.numShadow" opacity="0.45">{{ medalData.rank }}</text>
                    <text x="74" y="107.5" text-anchor="middle" font-family="system-ui, -apple-system, sans-serif" font-weight="800" font-size="33" :fill="activeMedalConfig.palette.numLight">{{ medalData.rank }}</text>
                    <text x="74" y="123" text-anchor="middle" font-family="system-ui, -apple-system, sans-serif" font-weight="700" font-size="12" letter-spacing="1.2" :fill="activeMedalConfig.palette.numLight" opacity="0.9">JUARA {{ medalData.rank }}</text>

                    <g clip-path="url(#medalClipCircle)">
                      <rect class="medal-anim-shimmer" x="45" y="36" width="26" height="120" fill="url(#medalSheenGrad)" />
                    </g>
                  </svg>
                </div>
              </div>
            </div>
          </div>

          <div :key="'copy-' + medalAnimKey" class="medal-anim-text medal-copy-wrap">
            <div class="medal-pills">
              <span
                class="medal-rank-pill"
                :style="{
                  background: activeMedalConfig.pillBg,
                  borderColor: activeMedalConfig.pillBorder,
                  color: activeMedalConfig.pillText,
                }"
              >
                {{ activeMedalConfig.rankLabel }}
              </span>
              <span v-if="medalData.time" class="medal-time-pill">{{ medalData.time }}</span>
            </div>
            <h3 class="medal-title">{{ activeMedalConfig.title }}</h3>
            <p class="medal-desc">{{ activeMedalConfig.desc }}</p>
          </div>

          <div class="medal-actions">
            <button type="button" class="medal-replay-btn" @click="replayMedal">Putar Ulang</button>
            <button type="button" class="medal-action-btn" @click="closeMedalModal">Lanjutkan</button>
          </div>
        </div>
      </div>
    </div>
  </StaffLayout>
</template>

<style scoped>
@keyframes medalDrop {
  0% { opacity: 0; transform: translateY(-38px) scale(0.45) rotate(-14deg); }
  55% { opacity: 1; transform: translateY(6px) scale(1.08) rotate(4deg); }
  78% { transform: translateY(-3px) scale(0.97) rotate(-2deg); }
  100% { opacity: 1; transform: translateY(0) scale(1) rotate(0deg); }
}
@keyframes medalFloat {
  0%, 100% { transform: translateY(0px); }
  50% { transform: translateY(-5px); }
}
@keyframes medalHaloPulse {
  0%, 100% { opacity: 0.45; transform: scale(0.94); }
  50% { opacity: 0.85; transform: scale(1.07); }
}
@keyframes medalShimmerSweep {
  0% { transform: translateX(-110px) rotate(24deg); opacity: 0; }
  20% { opacity: 0.7; }
  55%, 100% { transform: translateX(130px) rotate(24deg); opacity: 0; }
}
@keyframes medalSparkleTwinkle {
  0%, 100% { opacity: 0.15; transform: scale(0.6) rotate(0deg); }
  50% { opacity: 1; transform: scale(1.15) rotate(20deg); }
}
@keyframes medalTextRise {
  0% { opacity: 0; transform: translateY(10px); }
  100% { opacity: 1; transform: translateY(0); }
}
@keyframes medalDialogPop {
  0% { opacity: 0; transform: scale(0.92); }
  100% { opacity: 1; transform: scale(1); }
}
.medal-anim-drop { animation: medalDrop 0.72s cubic-bezier(0.22, 1, 0.36, 1) forwards; }
.medal-anim-float { animation: medalFloat 3.1s ease-in-out 0.75s infinite; }
.medal-anim-halo { animation: medalHaloPulse 2.4s ease-in-out infinite; }
.medal-anim-shimmer { animation: medalShimmerSweep 2.8s ease-in-out 0.75s infinite; }
.medal-anim-sparkle-1 { animation: medalSparkleTwinkle 1.9s ease-in-out 0.2s infinite; }
.medal-anim-sparkle-2 { animation: medalSparkleTwinkle 2.2s ease-in-out 0.8s infinite; }
.medal-anim-sparkle-3 { animation: medalSparkleTwinkle 2.0s ease-in-out 1.3s infinite; }
.medal-anim-text { animation: medalTextRise 0.45s ease-out 0.22s both; }

.medal-dialog {
  position: relative;
  width: 100%;
  max-width: 26rem;
  background: #ffffff;
  border: 1px solid #e5e7eb;
  border-radius: 1.5rem;
  padding: 1.75rem 1.5rem 1.5rem;
  box-shadow: 0 25px 50px -12px rgba(15, 23, 42, 0.25);
  overflow: hidden;
  text-align: center;
  animation: medalDialogPop 0.28s ease-out forwards;
}
.medal-confetti-canvas { position: absolute; inset: 0; width: 100%; height: 100%; pointer-events: none; }
.medal-close-x {
  position: absolute; top: 0.875rem; right: 0.875rem; z-index: 20; width: 2rem; height: 2rem;
  border-radius: 9999px; border: 1px solid #e2e8f0; background: rgba(255, 255, 255, 0.9);
  color: #64748b; display: inline-flex; align-items: center; justify-content: center; cursor: pointer;
}
.medal-close-x:hover { background: #f1f5f9; color: #0f172a; }
.medal-stage-content { position: relative; z-index: 10; display: flex; flex-direction: column; align-items: center; }
.medal-stage-box { position: relative; display: flex; align-items: center; justify-content: center; width: 156px; height: 156px; margin-bottom: 0.75rem; }
.medal-halo-ring { position: absolute; inset: 0.5rem; border-radius: 9999px; filter: blur(22px); }
.medal-mount { position: relative; z-index: 10; cursor: pointer; }
.medal-copy-wrap { width: 100%; max-width: 22rem; }
.medal-pills { display: flex; flex-wrap: wrap; align-items: center; justify-content: center; gap: 0.5rem; }
.medal-rank-pill { display: inline-block; padding: 0.1875rem 0.6875rem; border-radius: 9999px; font-size: 0.75rem; font-weight: 700; border: 1px solid transparent; }
.medal-time-pill { display: inline-block; padding: 0.1875rem 0.6875rem; border-radius: 9999px; font-size: 0.75rem; font-family: ui-monospace, monospace; color: #475569; background: #f8fafc; border: 1px solid #e2e8f0; }
.medal-title { margin: 0.625rem 0 0; font-size: 1.125rem; font-weight: 700; color: #1f2937; line-height: 1.35; }
.medal-desc { margin: 0.375rem 0 0; font-size: 0.8125rem; color: #64748b; line-height: 1.55; }
.medal-actions { margin-top: 1.375rem; width: 100%; display: flex; align-items: center; gap: 0.625rem; }
.medal-replay-btn { padding: 0.75rem 1rem; border-radius: 0.75rem; border: 1px solid #e2e8f0; background: #f8fafc; color: #334155; font-size: 0.875rem; font-weight: 600; cursor: pointer; white-space: nowrap; }
.medal-replay-btn:hover { background: #f1f5f9; border-color: #cbd5e1; }
.medal-action-btn { flex: 1; padding: 0.75rem 1.25rem; border-radius: 0.75rem; border: none; background: #2563eb; color: #ffffff; font-size: 0.9375rem; font-weight: 600; cursor: pointer; box-shadow: 0 10px 15px -3px rgba(37, 99, 235, 0.25); }
.medal-action-btn:hover { background: #1d4ed8; }
</style>
