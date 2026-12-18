<script setup>
import { computed, onMounted, ref } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const data = ref(null)
const loading = ref(true)
const error = ref('')
const success = ref('')

const filters = ref({
  start_date: '',
  end_date: '',
  user_id: '',
  department_id: '',
  position_id: '',
})

const hasActiveFilter = computed(
  () => !!(filters.value.user_id || filters.value.department_id || filters.value.position_id),
)

const createAbsenceModal = ref({
  open: false,
  user_id: '',
  attendance_date: new Date().toISOString().slice(0, 10),
  absence_type: 'Sakit',
  detail_note: '',
})

const editNoteModal = ref({
  open: false,
  attendance_id: null,
  user_name: '',
  attendance_date_label: '',
  absence_type: 'Sakit',
  detail_note: '',
})

const adjustModal = ref({
  open: false,
  type: 'checkin',
  user_id: null,
  user_name: '',
  attendance_date: '',
  date_formatted: '',
  in_time_label: '',
  time: '09:00',
  note: '',
})

const absenceTypes = ['Sakit', 'Izin', 'On Duty', 'Cuti', 'Public Holiday', 'Tukar PH']

function buildQuery() {
  const q = new URLSearchParams()
  if (filters.value.start_date) q.set('start_date', filters.value.start_date)
  if (filters.value.end_date) q.set('end_date', filters.value.end_date)
  if (filters.value.user_id) q.set('user_id', filters.value.user_id)
  if (filters.value.department_id) q.set('department_id', filters.value.department_id)
  if (filters.value.position_id) q.set('position_id', filters.value.position_id)
  return q.toString()
}

async function load() {
  error.value = ''
  try {
    const res = await apiRequest(`/admin/attendances?${buildQuery()}`, { token: auth.token })
    data.value = res.data
    filters.value.start_date = res.data.start_date
    filters.value.end_date = res.data.end_date
  } catch (err) {
    error.value = err.message || 'Gagal memuat data presensi.'
  } finally {
    loading.value = false
  }
}

function resetFilters() {
  filters.value = {
    start_date: '',
    end_date: '',
    user_id: '',
    department_id: '',
    position_id: '',
  }
  load()
}

async function exportExcel() {
  const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
  const resp = await fetch(`${base}/admin/attendances/export?${buildQuery()}`, {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  const blob = await resp.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `laporan-presensi-${filters.value.start_date}-sd-${filters.value.end_date}.xlsx`
  a.click()
  URL.revokeObjectURL(url)
}

function openCreateAbsence() {
  createAbsenceModal.value = {
    open: true,
    user_id: data.value?.users?.[0]?.id || '',
    attendance_date: new Date().toISOString().slice(0, 10),
    absence_type: 'Sakit',
    detail_note: '',
  }
}

function openNoteModal(grp, row) {
  if (row.has_record && row.id) {
    let type = 'Sakit'
    let detail = row.note || ''
    if (detail.includes(':')) {
      const idx = detail.indexOf(':')
      const first = detail.slice(0, idx).trim()
      if (absenceTypes.includes(first)) {
        type = first
        detail = detail.slice(idx + 1).trim()
      }
    }
    editNoteModal.value = {
      open: true,
      attendance_id: row.id,
      user_name: grp.user_name,
      attendance_date_label: row.date_formatted,
      absence_type: type,
      detail_note: detail,
    }
  } else {
    createAbsenceModal.value = {
      open: true,
      user_id: grp.user_id,
      attendance_date: row.date,
      absence_type: 'Sakit',
      detail_note: '',
    }
  }
}

async function submitCreateAbsence() {
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest('/admin/attendances/absence', {
      method: 'POST',
      token: auth.token,
      body: {
        user_id: Number(createAbsenceModal.value.user_id),
        attendance_date: createAbsenceModal.value.attendance_date,
        absence_type: createAbsenceModal.value.absence_type,
        detail_note: createAbsenceModal.value.detail_note,
      },
    })
    createAbsenceModal.value.open = false
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

async function submitEditNote() {
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest(`/admin/attendances/${editNoteModal.value.attendance_id}/note`, {
      method: 'POST',
      token: auth.token,
      body: {
        absence_type: editNoteModal.value.absence_type,
        detail_note: editNoteModal.value.detail_note,
      },
    })
    editNoteModal.value.open = false
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

async function deleteEditNote() {
  if (!editNoteModal.value.attendance_id || !window.confirm('Apakah Anda yakin ingin menghapus catatan presensi ini?')) return
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest(`/admin/attendances/${editNoteModal.value.attendance_id}/note`, {
      method: 'DELETE',
      token: auth.token,
    })
    editNoteModal.value.open = false
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

function openAdjust(type, grp, row) {
  const defTime =
    type === 'checkin'
      ? row.in_time !== '--' && row.in_time !== '-'
        ? row.in_time.slice(0, 5)
        : '09:00'
      : row.out_time !== '--' && row.out_time !== '-'
        ? row.out_time.slice(0, 5)
        : '17:00'
  adjustModal.value = {
    open: true,
    type,
    user_id: grp.user_id,
    user_name: grp.user_name,
    attendance_date: row.date,
    date_formatted: row.date_formatted,
    in_time_label: row.in_time,
    time: defTime,
    note: '',
  }
}

async function submitAdjust() {
  error.value = ''
  success.value = ''
  try {
    const endpoint =
      adjustModal.value.type === 'checkin'
        ? '/admin/attendances/adjust-checkin'
        : '/admin/attendances/adjust-checkout'
    const body =
      adjustModal.value.type === 'checkin'
        ? {
            user_id: adjustModal.value.user_id,
            attendance_date: adjustModal.value.attendance_date,
            checkin_time: adjustModal.value.time,
            note: adjustModal.value.note,
          }
        : {
            user_id: adjustModal.value.user_id,
            attendance_date: adjustModal.value.attendance_date,
            checkout_time: adjustModal.value.time,
            note: adjustModal.value.note,
          }
    const res = await apiRequest(endpoint, { method: 'POST', token: auth.token, body })
    adjustModal.value.open = false
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

onMounted(load)
</script>

<template>
  <AdminLayout>
    <!-- Header Section -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
      <div>
        <h1 class="text-2xl sm:text-3xl font-bold text-white mb-2">
          Data Presensi 📅
        </h1>
        <p class="text-gray-400 text-sm sm:text-base">Kelola daftar presensi staff di perusahaan Anda.</p>
      </div>
      <div class="shrink-0 flex flex-wrap gap-2">
        <button
          type="button"
          class="inline-flex items-center gap-2.5 px-5 py-2.5 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-semibold text-sm transition-all duration-300 shadow-lg shadow-blue-600/10 cursor-pointer"
          @click="openCreateAbsence"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v3m0 0v3m0-3h3m-3 0H9m12 0a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          Input Ketidakhadiran
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-2.5 px-5 py-2.5 rounded-xl bg-emerald-600 hover:bg-emerald-500 text-white font-semibold text-sm transition-all duration-300 shadow-lg shadow-emerald-600/10 cursor-pointer"
          @click="exportExcel"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
          </svg>
          Export Excel
        </button>
      </div>
    </div>

    <div v-if="success" class="mb-6 p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-sm">
      {{ success }}
    </div>
    <div v-if="error" class="mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm">
      {{ error }}
    </div>

    <!-- Filter Section -->
    <form class="mb-6 flex flex-wrap gap-4 items-end" @submit.prevent="load">
      <div class="flex flex-col gap-2 w-full sm:w-48">
        <label class="text-xs text-gray-400 font-semibold">Tanggal Mulai</label>
        <input
          v-model="filters.start_date"
          type="date"
          class="w-full bg-white/5 border border-white/10 rounded-xl px-4 py-2 text-white text-sm focus:outline-none focus:border-blue-500 scheme-dark"
        />
      </div>

      <div class="flex flex-col gap-2 w-full sm:w-48">
        <label class="text-xs text-gray-400 font-semibold">Tanggal Selesai</label>
        <input
          v-model="filters.end_date"
          type="date"
          class="w-full bg-white/5 border border-white/10 rounded-xl px-4 py-2 text-white text-sm focus:outline-none focus:border-blue-500 scheme-dark"
        />
      </div>

      <div class="flex flex-col gap-2 w-full sm:w-48">
        <label class="text-xs text-gray-400 font-semibold">Staff</label>
        <select
          v-model="filters.user_id"
          class="w-full bg-slate-900 border border-white/10 rounded-xl px-4 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
        >
          <option value="">Semua Staff</option>
          <option v-for="u in data?.users" :key="u.id" :value="u.id">{{ u.name }}</option>
        </select>
      </div>

      <div class="flex flex-col gap-2 w-full sm:w-48">
        <label class="text-xs text-gray-400 font-semibold">Departemen</label>
        <select
          v-model="filters.department_id"
          class="w-full bg-slate-900 border border-white/10 rounded-xl px-4 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
        >
          <option value="">Semua Departemen</option>
          <option v-for="d in data?.departments" :key="d.id" :value="d.id">{{ d.name }}</option>
        </select>
      </div>

      <div class="flex flex-col gap-2 w-full sm:w-48">
        <label class="text-xs text-gray-400 font-semibold">Jabatan</label>
        <select
          v-model="filters.position_id"
          class="w-full bg-slate-900 border border-white/10 rounded-xl px-4 py-2 text-white text-sm focus:outline-none focus:border-blue-500"
        >
          <option value="">Semua Jabatan</option>
          <option v-for="p in data?.positions" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
      </div>

      <div class="flex gap-2 w-full sm:w-auto">
        <button
          type="submit"
          class="flex-1 sm:flex-initial px-5 py-2 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-semibold text-sm transition-all duration-200 cursor-pointer"
        >
          Filter
        </button>
        <button
          v-if="hasActiveFilter"
          type="button"
          class="flex-1 sm:flex-initial px-5 py-2 rounded-xl bg-white/10 hover:bg-white/20 text-white font-semibold text-sm transition-all duration-200 cursor-pointer"
          @click="resetFilters"
        >
          Reset
        </button>
      </div>
    </form>

    <!-- Table Card -->
    <div v-if="loading" class="bg-slate-900/90 border border-white/10 rounded-2xl p-10 text-center text-sm text-gray-400">
      Memuat rekap presensi...
    </div>

    <div v-else-if="data" class="bg-slate-900/90 border border-white/10 rounded-2xl overflow-hidden shadow-xl">
      <div class="overflow-x-auto max-h-162.5 relative">
        <table class="w-full text-left border-collapse whitespace-nowrap">
          <thead>
            <tr class="border-b border-white/10 bg-slate-900 text-gray-300 text-xs uppercase font-semibold tracking-wider">
              <th class="px-3 py-4 sticky top-0 left-0 bg-slate-900 z-30 border-r border-white/10 w-28 max-w-30 text-xs">Nama</th>
              <th class="px-3 py-4 sticky top-0 bg-slate-900 z-20 w-28 max-w-30 text-xs">Jabatan</th>
              <th class="px-2 py-4 sticky top-0 bg-slate-900 z-20 w-22 max-w-24 text-xs tracking-normal">Departemen</th>
              <th class="px-6 py-4 sticky top-0 bg-slate-900 z-20">Tanggal</th>
              <th class="px-6 py-4 sticky top-0 bg-slate-900 z-20">Masuk</th>
              <th class="px-6 py-4 sticky top-0 bg-slate-900 z-20">Keterlambatan</th>
              <th class="px-6 py-4 sticky top-0 bg-slate-900 z-20">Pulang</th>
              <th class="px-6 py-4 sticky top-0 bg-slate-900 z-20">Lemburan</th>
              <th class="px-6 py-4 sticky top-0 bg-slate-900 z-20">Catatan</th>
              <th class="px-6 py-4 sticky top-0 bg-slate-900 z-20">Lokasi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/5 text-sm text-gray-300">
            <template v-for="grp in data.groups" :key="grp.user_id">
              <tr
                v-for="(r, rIdx) in grp.rows"
                :key="`${grp.user_id}-${r.date}`"
                :class="[
                  r.is_sunday ? 'bg-red-500/10 text-red-200/90' : 'hover:bg-white/5',
                  rIdx === 0 ? 'border-t border-white/10' : '',
                  'transition-all duration-200',
                ]"
              >
                <td
                  v-if="rIdx === 0"
                  :rowspan="grp.rows.length"
                  class="px-3 py-4 font-semibold text-white align-top border-r border-white/10 sticky left-0 bg-slate-900 z-10 shadow-[2px_0_5px_rgba(0,0,0,0.15)] w-28 max-w-30 whitespace-normal text-xs leading-relaxed"
                >
                  <div class="sticky top-16">
                    <div>{{ grp.user_name }}</div>
                    <div class="mt-2 space-y-0.5 text-[10px] font-normal text-gray-400">
                      <div>Telat: <span class="text-rose-400 font-semibold">{{ grp.sum_tardiness }}</span></div>
                      <div>Lembur: <span class="text-emerald-400 font-semibold">{{ grp.sum_overtime }}</span></div>
                      <div>
                        Final:
                        <span :class="grp.final_overtime_seconds < 0 ? 'text-rose-400 font-semibold' : 'text-emerald-400 font-semibold'">
                          {{ grp.final_overtime }}
                        </span>
                      </div>
                    </div>
                  </div>
                </td>
                <td
                  v-if="rIdx === 0"
                  :rowspan="grp.rows.length"
                  class="px-3 py-4 text-gray-400 align-top border-r border-white/10 w-28 max-w-30 whitespace-normal text-xs leading-relaxed"
                >
                  <div class="sticky top-16">{{ grp.position_name }}</div>
                </td>
                <td
                  v-if="rIdx === 0"
                  :rowspan="grp.rows.length"
                  class="px-2 py-4 text-gray-400 align-top border-r border-white/10 w-22 max-w-24 whitespace-normal break-words text-xs leading-relaxed"
                >
                  <div class="sticky top-16">{{ grp.department_name }}</div>
                </td>

                <td class="px-6 py-4 text-gray-400">{{ r.date_formatted }}</td>

                <td v-if="r.is_sunday && r.is_absence && r.in_time === '--'" colspan="4" class="px-6 py-4 text-center font-extrabold text-rose-400 tracking-widest text-xs select-none">
                  HARI MINGGU
                </td>
                <template v-else>
                  <!-- Masuk -->
                  <td class="px-6 py-4">
                    <div v-if="r.in_time === '--'" class="flex items-center gap-1.5">
                      <span class="text-gray-500 font-bold">--</span>
                      <button
                        v-if="r.can_adjust_checkin"
                        type="button"
                        class="text-emerald-400 hover:text-emerald-300 p-1 transition duration-200 cursor-pointer"
                        title="Sesuaikan Jam Masuk"
                        @click="openAdjust('checkin', grp, r)"
                      >
                        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v3m0 0v3m0-3h3m-3 0H9m12 0a9 9 0 11-18 0 9 9 0 0118 0z" />
                        </svg>
                      </button>
                    </div>
                    <div v-else class="flex items-center gap-1.5">
                      <span class="inline-flex items-center px-2.5 py-1.5 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                        {{ r.in_time }}
                      </span>
                      <button
                        v-if="r.can_adjust_checkin"
                        type="button"
                        class="text-emerald-400 hover:text-emerald-300 p-1 transition duration-200 cursor-pointer"
                        title="Edit Jam Masuk"
                        @click="openAdjust('checkin', grp, r)"
                      >
                        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                        </svg>
                      </button>
                    </div>
                  </td>

                  <!-- Keterlambatan -->
                  <td
                    class="px-6 py-4 font-semibold"
                    :class="r.in_time === '--' || r.tardiness === '00:00:00' ? 'text-gray-500' : 'text-rose-400'"
                  >
                    {{ r.in_time === '--' ? '--' : r.tardiness }}
                  </td>

                  <!-- Pulang -->
                  <td class="px-6 py-4">
                    <span v-if="r.out_time === '--'" class="text-gray-500 font-bold">--</span>
                    <div v-else-if="r.out_time !== '-'" class="flex items-center gap-1.5">
                      <span class="inline-flex items-center px-2.5 py-1.5 rounded-full text-xs font-semibold bg-blue-500/10 text-blue-400 border border-blue-500/20">
                        {{ r.out_time }}
                      </span>
                      <button
                        type="button"
                        class="text-blue-400 hover:text-blue-300 p-1 transition duration-200 cursor-pointer"
                        title="Edit Jam Pulang"
                        @click="openAdjust('checkout', grp, r)"
                      >
                        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                        </svg>
                      </button>
                    </div>
                    <div v-else class="flex items-center gap-1.5">
                      <span class="text-gray-500">-</span>
                      <button
                        v-if="r.can_adjust_checkout"
                        type="button"
                        class="text-blue-400 hover:text-blue-300 p-1 transition duration-200 cursor-pointer"
                        title="Sesuaikan Jam Pulang"
                        @click="openAdjust('checkout', grp, r)"
                      >
                        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v3m0 0v3m0-3h3m-3 0H9m12 0a9 9 0 11-18 0 9 9 0 0118 0z" />
                        </svg>
                      </button>
                    </div>
                  </td>

                  <!-- Lemburan -->
                  <td
                    class="px-6 py-4 font-semibold"
                    :class="r.out_time === '--' || r.overtime === '00:00:00' ? 'text-gray-500' : 'text-amber-400'"
                  >
                    {{ r.out_time === '--' ? '--' : r.overtime }}
                  </td>
                </template>

                <!-- Catatan -->
                <td class="px-6 py-4">
                  <div class="flex items-center gap-2 max-w-50">
                    <span class="text-xs text-gray-400 truncate max-w-37.5" :title="r.display_note">{{ r.display_note }}</span>
                    <button
                      type="button"
                      class="text-blue-400 hover:text-blue-300 p-1 shrink-0 transition duration-200 cursor-pointer"
                      @click="openNoteModal(grp, r)"
                    >
                      <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5H6a2 2 0 00-2 2v11a2 2 0 002 2h11a2 2 0 002-2v-5m-1.414-9.414a2 2 0 112.828 2.828L11.828 15H9v-2.828l8.586-8.586z" />
                      </svg>
                    </button>
                  </div>
                </td>

                <!-- Lokasi -->
                <td class="px-6 py-4">
                  <div class="flex flex-col text-[11px] gap-1 leading-tight text-gray-400">
                    <template v-if="r.out_location === '-' || (r.in_location === r.out_location && !r.in_location_lat && !r.out_location_lat)">
                      <div class="flex items-center gap-1.5">
                        <span>{{ r.in_location || '-' }}</span>
                        <a
                          v-if="r.in_location_lat !== null && r.in_location_lng !== null"
                          :href="`https://www.google.com/maps?q=${r.in_location_lat},${r.in_location_lng}`"
                          target="_blank"
                          rel="noopener noreferrer"
                          class="text-[10px] font-semibold text-blue-400 hover:underline"
                        >
                          Maps
                        </a>
                      </div>
                    </template>
                    <template v-else>
                      <div class="flex items-center gap-1.5">
                        <span class="text-[9px] font-bold text-emerald-400 bg-emerald-500/10 px-1 rounded uppercase tracking-wider">In</span>
                        <span>{{ r.in_location || '-' }}</span>
                        <a
                          v-if="r.in_location_lat !== null && r.in_location_lng !== null"
                          :href="`https://www.google.com/maps?q=${r.in_location_lat},${r.in_location_lng}`"
                          target="_blank"
                          rel="noopener noreferrer"
                          class="text-[10px] font-semibold text-blue-400 hover:underline"
                        >
                          Maps
                        </a>
                      </div>
                      <div class="flex items-center gap-1.5">
                        <span class="text-[9px] font-bold text-blue-400 bg-blue-500/10 px-1 rounded uppercase tracking-wider">Out</span>
                        <span>{{ r.out_location || '-' }}</span>
                        <a
                          v-if="r.out_location_lat !== null && r.out_location_lng !== null"
                          :href="`https://www.google.com/maps?q=${r.out_location_lat},${r.out_location_lng}`"
                          target="_blank"
                          rel="noopener noreferrer"
                          class="text-[10px] font-semibold text-blue-400 hover:underline"
                        >
                          Maps
                        </a>
                      </div>
                    </template>
                  </div>
                </td>
              </tr>
            </template>

            <tr v-if="!data.groups?.length">
              <td colspan="10" class="px-6 py-12 text-center text-gray-500">
                Tidak ada data presensi.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Edit Note Modal -->
    <div v-if="editNoteModal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="bg-slate-900 border border-white/10 rounded-3xl p-6 sm:p-8 max-w-lg w-full shadow-2xl relative">
        <h3 class="text-xl font-bold text-white mb-2 leading-snug">Form Note 📝</h3>
        <p class="text-xs text-gray-400 mb-6 leading-relaxed">
          Menyunting catatan presensi untuk <span class="font-semibold text-white">{{ editNoteModal.user_name }}</span> tanggal
          <span class="font-semibold text-white">{{ editNoteModal.attendance_date_label }}</span>.
        </p>

        <form @submit.prevent="submitEditNote">
          <div class="space-y-4 mb-6">
            <div>
              <label class="text-xs text-gray-400 font-semibold mb-2 block">Tipe Note</label>
              <select v-model="editNoteModal.absence_type" required class="w-full bg-slate-800 border border-white/10 rounded-xl px-4 py-2.5 text-white text-sm focus:outline-none focus:border-blue-500">
                <option v-for="t in absenceTypes" :key="t" :value="t">{{ t }}</option>
              </select>
            </div>
            <div>
              <label class="text-xs text-gray-400 font-semibold mb-2 block">Detail Keterangan</label>
              <textarea
                v-model="editNoteModal.detail_note"
                rows="3"
                placeholder="Detail alasan/catatan..."
                class="w-full bg-white/5 border border-white/10 rounded-2xl px-4 py-3 text-white text-sm focus:outline-none focus:border-blue-500 resize-none"
              ></textarea>
            </div>
          </div>

          <div class="flex flex-col sm:flex-row gap-3 justify-between items-center">
            <button
              type="button"
              class="w-full sm:w-auto py-2.5 px-4 rounded-xl bg-rose-500/10 hover:bg-rose-500/20 text-rose-400 border border-rose-500/20 font-semibold text-sm transition flex items-center justify-center gap-1.5 cursor-pointer"
              @click="deleteEditNote"
            >
              Hapus Catatan
            </button>
            <div class="flex flex-col sm:flex-row gap-3 w-full sm:w-auto justify-end">
              <button type="button" class="w-full sm:w-auto py-2.5 px-5 rounded-xl bg-white/10 hover:bg-white/20 text-white font-semibold text-sm cursor-pointer" @click="editNoteModal.open = false">
                Batal
              </button>
              <button type="submit" class="w-full sm:w-auto py-2.5 px-5 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-semibold text-sm shadow-lg shadow-blue-500/10 cursor-pointer">
                Simpan Perubahan
              </button>
            </div>
          </div>
        </form>
      </div>
    </div>

    <!-- Input Absence Note Modal -->
    <div v-if="createAbsenceModal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="bg-slate-900 border border-white/10 rounded-3xl p-6 sm:p-8 max-w-lg w-full shadow-2xl relative">
        <h3 class="text-xl font-bold text-white mb-2 leading-snug">Form Note 📝</h3>
        <p class="text-xs text-gray-400 mb-6 leading-relaxed">
          Catat keterangan izin, sakit, atau ketidakhadiran staff untuk tanggal tertentu.
        </p>

        <form @submit.prevent="submitCreateAbsence">
          <div class="space-y-4 mb-6">
            <div>
              <label class="text-xs text-gray-400 font-semibold mb-2 block">Pilih Staff</label>
              <select v-model="createAbsenceModal.user_id" required class="w-full bg-slate-800 border border-white/10 rounded-xl px-4 py-2.5 text-white text-sm focus:outline-none focus:border-blue-500">
                <option value="">-- Pilih Staff --</option>
                <option v-for="u in data?.users" :key="u.id" :value="u.id">{{ u.name }}</option>
              </select>
            </div>
            <div>
              <label class="text-xs text-gray-400 font-semibold mb-2 block">Tanggal</label>
              <input v-model="createAbsenceModal.attendance_date" type="date" required class="w-full bg-white/5 border border-white/10 rounded-xl px-4 py-2.5 text-white text-sm focus:outline-none focus:border-blue-500 scheme-dark" />
            </div>
            <div>
              <label class="text-xs text-gray-400 font-semibold mb-2 block">Tipe Ketidakhadiran</label>
              <select v-model="createAbsenceModal.absence_type" required class="w-full bg-slate-800 border border-white/10 rounded-xl px-4 py-2.5 text-white text-sm focus:outline-none focus:border-blue-500">
                <option v-for="t in absenceTypes" :key="t" :value="t">{{ t }}</option>
              </select>
            </div>
            <div>
              <label class="text-xs text-gray-400 font-semibold mb-2 block">Detail Keterangan</label>
              <textarea
                v-model="createAbsenceModal.detail_note"
                rows="3"
                placeholder="Detail alasan ketidakhadiran (misal: Demam tinggi, Acara keluarga)..."
                class="w-full bg-white/5 border border-white/10 rounded-2xl px-4 py-3 text-white text-sm focus:outline-none focus:border-blue-500 resize-none"
              ></textarea>
            </div>
          </div>

          <div class="flex flex-col sm:flex-row gap-3 justify-end">
            <button type="button" class="w-full sm:w-auto py-2.5 px-5 rounded-xl bg-white/10 hover:bg-white/20 text-white font-semibold text-sm cursor-pointer" @click="createAbsenceModal.open = false">
              Batal
            </button>
            <button type="submit" class="w-full sm:w-auto py-2.5 px-5 rounded-xl bg-blue-600 hover:bg-blue-500 text-white font-semibold text-sm shadow-lg shadow-blue-500/10 cursor-pointer">
              Simpan Catatan
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Adjust Checkin / Checkout Modal -->
    <div v-if="adjustModal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="bg-slate-900 border border-white/10 rounded-3xl p-6 sm:p-8 max-w-lg w-full shadow-2xl relative">
        <h3 class="text-xl font-bold text-white mb-2 leading-snug">
          {{ adjustModal.type === 'checkin' ? 'Sesuaikan Jam Masuk ⏱️' : 'Sesuaikan Jam Pulang ⏱️' }}
        </h3>
        <p class="text-xs text-gray-400 mb-6 leading-relaxed">
          {{ adjustModal.type === 'checkin' ? 'Menyesuaikan jam masuk untuk' : 'Menyesuaikan jam pulang untuk' }}
          <span class="font-semibold text-white">{{ adjustModal.user_name }}</span> tanggal
          <span class="font-semibold text-white">{{ adjustModal.date_formatted }}</span>.
        </p>

        <form @submit.prevent="submitAdjust">
          <div class="space-y-4 mb-6">
            <div v-if="adjustModal.type === 'checkout'" class="bg-white/5 border border-white/10 rounded-xl p-3 text-xs text-gray-300">
              Jam Masuk Staff: <span class="font-semibold text-emerald-400">{{ adjustModal.in_time_label }}</span>
            </div>
            <div>
              <label class="text-xs text-gray-400 font-semibold mb-2 block">
                {{ adjustModal.type === 'checkin' ? 'Jam Masuk' : 'Jam Pulang' }}
              </label>
              <input v-model="adjustModal.time" type="time" required class="w-full bg-white/5 border border-white/10 rounded-xl px-4 py-2.5 text-white text-sm focus:outline-none focus:border-blue-500 scheme-dark" />
            </div>
            <div>
              <label class="text-xs text-gray-400 font-semibold mb-2 block">Keterangan / Alasan</label>
              <textarea
                v-model="adjustModal.note"
                rows="2"
                :placeholder="adjustModal.type === 'checkin' ? 'Alasan penyesuaian (misal: Lupa absen masuk, kendala sistem)...' : 'Alasan penyesuaian (misal: Lupa absen pulang)...'"
                class="w-full bg-white/5 border border-white/10 rounded-2xl px-4 py-3 text-white text-sm focus:outline-none focus:border-blue-500 resize-none"
              ></textarea>
            </div>
          </div>

          <div class="flex flex-col sm:flex-row gap-3 justify-end">
            <button type="button" class="w-full sm:w-auto py-2.5 px-5 rounded-xl bg-white/10 hover:bg-white/20 text-white font-semibold text-sm cursor-pointer" @click="adjustModal.open = false">
              Batal
            </button>
            <button
              type="submit"
              :class="[
                'w-full sm:w-auto py-2.5 px-5 rounded-xl text-white font-semibold text-sm shadow-lg cursor-pointer',
                adjustModal.type === 'checkin' ? 'bg-emerald-600 hover:bg-emerald-500' : 'bg-blue-600 hover:bg-blue-500',
              ]"
            >
              {{ adjustModal.type === 'checkin' ? 'Simpan Jam Masuk' : 'Simpan Jam Pulang' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </AdminLayout>
</template>
