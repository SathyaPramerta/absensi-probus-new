<script setup>
import { computed, onMounted, ref } from 'vue'
import MedicalCertificateModal from '@/components/MedicalCertificateModal.vue'
import PublicHolidaysReference from '@/components/PublicHolidaysReference.vue'
import StaffLayout from '@/layouts/StaffLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { categoryBadgeClass, formatDateId, truncateText } from '@/utils/leaveBadges'
import { openLeavePdfPreview } from '@/utils/leavePdf'

const auth = useAuthStore()

const loading = ref(true)
const submitting = ref(false)
const data = ref(null)
const currentPage = ref(1)
const selectedPhYear = ref(new Date().getFullYear())
const errorMessage = ref('')
const successMessage = ref('')

// Leave Request Modal
const showLeaveModal = ref(false)
const leaveForm = ref({
  start_date: '',
  end_date: '',
  reason: '',
  items: [{ start_date: '', end_date: '', category: 'Cuti', note: '' }],
})

// Sick Leave Modal
const showSickModal = ref(false)
const sickForm = ref({
  start_date: '',
  end_date: '',
  reason: '',
  file: null,
  previewUrl: '',
})

// Medical Certificate Modal
const medCertModal = ref({
  open: false,
  url: '',
  staffName: '',
  dateRange: '',
  reason: '',
})

function openMedicalCertificate(lr) {
  medCertModal.value = {
    open: true,
    url: lr.medical_certificate_url,
    staffName: auth.user?.name || 'Staf',
    dateRange: `${formatDateId(lr.start_date)} - ${formatDateId(lr.end_date)}`,
    reason: lr.reason || '-',
  }
}

function diffWorkingDays(startStr, endStr) {
  if (!startStr || !endStr) return 0
  const s = new Date(`${startStr}T00:00:00`)
  const e = new Date(`${endStr}T00:00:00`)
  if (Number.isNaN(s.getTime()) || Number.isNaN(e.getTime()) || e < s) return 0
  let count = 0
  const cur = new Date(s)
  while (cur <= e) {
    if (cur.getDay() !== 0) count++
    cur.setDate(cur.getDate() + 1)
  }
  return count
}

const mainTotalDays = computed(() => diffWorkingDays(leaveForm.value.start_date, leaveForm.value.end_date))
const sickTotalDays = computed(() => diffWorkingDays(sickForm.value.start_date, sickForm.value.end_date))

const itemsTotalDays = computed(() =>
  leaveForm.value.items.reduce((sum, it) => sum + diffWorkingDays(it.start_date, it.end_date), 0),
)

const isConsistencyOk = computed(() => mainTotalDays.value > 0 && itemsTotalDays.value === mainTotalDays.value)

const deductedLeaveDays = computed(() =>
  leaveForm.value.items
    .filter((it) => it.category === 'Cuti')
    .reduce((sum, it) => sum + diffWorkingDays(it.start_date, it.end_date), 0),
)

const simulatedRemainingDays = computed(() => {
  const cur = data.value?.quota?.remaining_days ?? 0
  return cur - deductedLeaveDays.value
})

const categoryOptions = computed(() => {
  const base = data.value?.quota?.can_take_annual_leave
    ? [{ value: 'Cuti', label: 'Cuti (Tahunan)' }]
    : [{ value: 'Izin Meninggalkan Tugas', label: 'Izin Meninggalkan Tugas' }]
  return [
    ...base,
    { value: 'Cuti Khusus', label: 'Cuti Khusus' },
    { value: 'Izin Pulang Cepat', label: 'Izin Pulang Cepat' },
    { value: 'Izin Datang Terlambat', label: 'Izin Datang Terlambat' },
    { value: 'Tukar PH', label: 'Tukar PH (Off)' },
    { value: 'Public Holiday', label: 'Public Holiday' },
  ]
})

async function fetchLeaves(page = currentPage.value, phYear = selectedPhYear.value) {
  errorMessage.value = ''
  try {
    const res = await apiRequest(`/staff/leaves?page=${page}&ph_year=${phYear}`, {
      token: auth.token,
    })
    data.value = res.data
    currentPage.value = res.data.page
    selectedPhYear.value = res.data.ph_year
  } catch (err) {
    errorMessage.value = err.message || 'Gagal memuat data cuti.'
  } finally {
    loading.value = false
  }
}

function openLeaveModal() {
  const defaultCat = data.value?.quota?.can_take_annual_leave ? 'Cuti' : 'Izin Meninggalkan Tugas'
  const today = new Date().toISOString().slice(0, 10)
  leaveForm.value = {
    start_date: today,
    end_date: today,
    reason: '',
    items: [{ start_date: today, end_date: today, category: defaultCat, note: '' }],
  }
  showLeaveModal.value = true
}

function onMainDateChange() {
  if (leaveForm.value.end_date && leaveForm.value.start_date && leaveForm.value.end_date < leaveForm.value.start_date) {
    leaveForm.value.end_date = leaveForm.value.start_date
  }
  if (leaveForm.value.items.length === 1) {
    leaveForm.value.items[0].start_date = leaveForm.value.start_date
    leaveForm.value.items[0].end_date = leaveForm.value.end_date
  }
}

function addLeaveItem() {
  const last = leaveForm.value.items[leaveForm.value.items.length - 1]
  let nextStart = leaveForm.value.start_date
  if (last?.end_date) {
    const d = new Date(`${last.end_date}T00:00:00`)
    d.setDate(d.getDate() + 1)
    nextStart = d.toISOString().slice(0, 10)
  }
  if (leaveForm.value.end_date && nextStart > leaveForm.value.end_date) {
    nextStart = leaveForm.value.end_date
  }
  leaveForm.value.items.push({
    start_date: nextStart,
    end_date: leaveForm.value.end_date || nextStart,
    category: 'Tukar PH',
    note: '',
  })
}

function removeLeaveItem(index) {
  if (leaveForm.value.items.length > 1) {
    leaveForm.value.items.splice(index, 1)
  }
}

async function submitLeaveRequest() {
  errorMessage.value = ''
  successMessage.value = ''
  submitting.value = true
  try {
    const res = await apiRequest('/staff/leaves', {
      method: 'POST',
      token: auth.token,
      body: leaveForm.value,
    })
    showLeaveModal.value = false
    successMessage.value = res.message
    await fetchLeaves(1, selectedPhYear.value)
  } catch (err) {
    errorMessage.value = err.message || 'Gagal mengirim pengajuan cuti.'
  } finally {
    submitting.value = false
  }
}

function openSickModal() {
  const today = new Date().toISOString().slice(0, 10)
  sickForm.value = {
    start_date: today,
    end_date: today,
    reason: '',
    file: null,
    previewUrl: '',
  }
  showSickModal.value = true
}

function onSickFileChange(e) {
  const file = e.target.files?.[0] || null
  sickForm.value.file = file
  if (file && file.type.startsWith('image/')) {
    sickForm.value.previewUrl = URL.createObjectURL(file)
  } else {
    sickForm.value.previewUrl = ''
  }
}

function clearSickFile() {
  sickForm.value.file = null
  sickForm.value.previewUrl = ''
}

async function submitSickLeave() {
  if (!sickForm.value.file) {
    errorMessage.value = 'Wajib mengunggah surat keterangan dokter.'
    return
  }
  errorMessage.value = ''
  successMessage.value = ''
  submitting.value = true
  try {
    const fd = new FormData()
    fd.append('start_date', sickForm.value.start_date)
    fd.append('end_date', sickForm.value.end_date)
    fd.append('reason', sickForm.value.reason)
    fd.append('medical_certificate', sickForm.value.file)

    const res = await apiRequest('/staff/leaves/sick', {
      method: 'POST',
      token: auth.token,
      body: fd,
    })
    showSickModal.value = false
    successMessage.value = res.message
    await fetchLeaves(1, selectedPhYear.value)
  } catch (err) {
    errorMessage.value = err.message || 'Gagal mengirim pengajuan izin sakit.'
  } finally {
    submitting.value = false
  }
}

async function cancelLeave(id) {
  if (!window.confirm('Apakah Anda yakin ingin membatalkan pengajuan cuti ini?')) return
  errorMessage.value = ''
  successMessage.value = ''
  try {
    const res = await apiRequest(`/staff/leaves/${id}/cancel`, {
      method: 'POST',
      token: auth.token,
    })
    successMessage.value = res.message
    await fetchLeaves(currentPage.value, selectedPhYear.value)
  } catch (err) {
    errorMessage.value = err.message || 'Gagal membatalkan pengajuan.'
  }
}

onMounted(() => {
  fetchLeaves(1, selectedPhYear.value)
})
</script>

<template>
  <StaffLayout>
    <!-- Header Section -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
      <div>
        <h1 class="text-2xl sm:text-3xl font-bold text-gray-900 mb-1">
          <span class="inline-flex items-center gap-2.5">
            Pengajuan Cuti &amp; Off
            <svg class="w-7 h-7 text-blue-600 inline-block" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
            </svg>
          </span>
        </h1>
        <p class="text-gray-500 text-sm">Kelola dan ajukan permohonan Cuti Tahunan, Tukar PH, atau Izin Meninggalkan Tugas.</p>
      </div>
      <div class="flex flex-wrap items-center gap-3">
        <button
          type="button"
          class="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-linear-to-r from-amber-500 to-orange-500 text-white font-semibold text-sm shadow-lg shadow-amber-500/25 hover:shadow-amber-500/40 hover:from-amber-400 hover:to-orange-400 transition duration-300 cursor-pointer"
          @click="openSickModal"
        >
          <svg class="w-5 h-5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-3-3v6m-7 4h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
          </svg>
          Form Izin Sakit
        </button>

        <button
          type="button"
          class="inline-flex items-center gap-2 px-5 py-3 rounded-xl bg-linear-to-r from-blue-600 to-indigo-600 text-white font-semibold text-sm shadow-lg shadow-blue-500/25 hover:shadow-blue-500/40 hover:from-blue-500 hover:to-indigo-500 transition duration-300 cursor-pointer"
          @click="openLeaveModal"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          Form Cuti / Off
        </button>
      </div>
    </div>

    <!-- Flash Alerts -->
    <div v-if="successMessage" class="mb-6 p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-700 text-sm flex items-center gap-3 shadow-sm">
      <svg class="w-5 h-5 shrink-0 text-emerald-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
      </svg>
      <span>{{ successMessage }}</span>
    </div>
    <div v-if="errorMessage" class="mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-700 text-sm flex items-center gap-3 shadow-sm">
      <svg class="w-5 h-5 shrink-0 text-rose-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
      </svg>
      <span>{{ errorMessage }}</span>
    </div>

    <div v-if="loading" class="bg-white border border-gray-200/80 rounded-2xl p-8 text-center text-sm text-gray-500 shadow-sm">
      Memuat data cuti...
    </div>

    <div v-else-if="data">
      <!-- Quota Cards Grid -->
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 sm:gap-6 mb-8">
        <!-- Card 1: Status Hak Cuti -->
        <div class="bg-white border border-gray-200/80 rounded-2xl p-5 shadow-sm">
          <div class="flex items-center justify-between mb-3">
            <span class="text-xs font-semibold text-gray-400 uppercase tracking-wider">Status Masa Kerja</span>
            <span class="p-2 rounded-xl bg-blue-50 text-blue-600">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 13.255A23.931 23.931 0 0112 15c-3.183 0-6.22-.62-9-1.745M16 6V4a2 2 0 00-2-2h-4a2 2 0 00-2 2v2m4 6h.01M5 20h14a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
              </svg>
            </span>
          </div>
          <div class="mb-1">
            <span
              v-if="data.quota.is_eligible"
              class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200"
            >
              <span class="w-1.5 h-1.5 rounded-full bg-emerald-500"></span>
              Eligible Cuti Tahunan
            </span>
            <span
              v-else
              class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-full text-xs font-semibold bg-amber-50 text-amber-700 border border-amber-200"
            >
              <span class="w-1.5 h-1.5 rounded-full bg-amber-500"></span>
              {{ auth.user?.official_date ? 'Belum Genap 1 Tahun' : 'Masa Probation' }}
            </span>
          </div>
          <p class="text-xs text-gray-500 mt-2">
            {{ auth.user?.official_date ? `Resmi: ${formatDateId(auth.user.official_date)}` : `Masuk: ${auth.user?.join_date ? formatDateId(auth.user.join_date) : '-'} (Probation)` }}
          </p>
        </div>

        <!-- Card 2: Kuota Cuti Tahunan -->
        <div class="bg-white border border-gray-200/80 rounded-2xl p-5 shadow-sm">
          <div class="flex items-center justify-between mb-3">
            <span class="text-xs font-semibold text-gray-400 uppercase tracking-wider">Kuota Cuti ({{ new Date().getFullYear() }})</span>
            <span class="p-2 rounded-xl bg-emerald-50 text-emerald-600">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
              </svg>
            </span>
          </div>
          <div class="flex items-baseline gap-1.5 mb-1">
            <span :class="['text-2xl font-bold', data.quota.remaining_days > 0 ? 'text-emerald-600' : 'text-rose-600']">
              {{ data.quota.remaining_days }}
            </span>
            <span class="text-lg font-semibold text-gray-400">/ {{ data.quota.quota_total }}</span>
            <span class="text-sm font-normal text-gray-500">Hari</span>
          </div>
          <p class="text-xs text-gray-500">
            Sisa {{ data.quota.remaining_days }} dari {{ data.quota.quota_total }} hari cuti{{ data.quota.remaining_days <= 0 ? ' (gunakan Izin Tugas)' : '' }}.
          </p>
        </div>
      </div>

      <!-- Main Grid: 3 Columns Requests + 1 Column Public Holidays -->
      <div class="grid grid-cols-1 lg:grid-cols-4 gap-8">
        <div class="lg:col-span-3 space-y-6">
          <div class="bg-white border border-gray-200/80 rounded-2xl shadow-sm overflow-hidden">
            <div class="p-5 sm:p-6 border-b border-gray-100 flex items-center justify-between">
              <div>
                <h2 class="text-base font-bold text-gray-900">Riwayat Pengajuan Cuti / Off</h2>
                <p class="text-xs text-gray-500 mt-0.5">Daftar permohonan yang telah Anda ajukan beserta status persetujuan.</p>
              </div>
            </div>

            <!-- Desktop Table View -->
            <div class="hidden md:block overflow-x-auto">
              <table class="w-full text-left border-collapse whitespace-nowrap">
                <thead>
                  <tr class="border-b border-gray-100 bg-gray-50/50 text-gray-500 text-xs uppercase font-semibold tracking-wider">
                    <th class="px-6 py-3.5">Rentang &amp; Durasi</th>
                    <th class="px-6 py-3.5">Rincian Kategori</th>
                    <th class="px-6 py-3.5">Alasan</th>
                    <th class="px-6 py-3.5 text-center">Status</th>
                    <th class="px-6 py-3.5 text-right">Aksi</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-gray-100 text-sm">
                  <tr v-for="req in data.leave_requests" :key="req.id" class="hover:bg-slate-50/70 transition">
                    <td class="px-6 py-4">
                      <div class="font-semibold text-gray-900">
                        {{ formatDateId(req.start_date) }} s/d {{ formatDateId(req.end_date) }}
                      </div>
                      <div class="text-xs text-blue-600 font-medium mt-0.5">Total: {{ req.total_days }} Hari</div>
                    </td>
                    <td class="px-6 py-4">
                      <div class="flex flex-wrap gap-1.5 max-w-xs">
                        <span
                          v-for="item in req.items"
                          :key="item.id"
                          class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-medium border"
                          :class="categoryBadgeClass(item.category)"
                        >
                          <span>{{ item.category }}</span>
                          <span class="font-bold">({{ item.days_count }}h)</span>
                          <span v-if="item.note" class="text-[10px] opacity-80 italic font-normal">• {{ truncateText(item.note, 18) }}</span>
                        </span>
                      </div>
                    </td>
                    <td class="px-6 py-4">
                      <div class="text-gray-700 text-xs max-w-xs truncate" :title="req.reason">{{ req.reason }}</div>
                      <div v-if="req.medical_certificate_url" class="mt-1">
                        <button
                          type="button"
                          class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-[11px] font-semibold text-amber-800 bg-amber-50 hover:bg-amber-100 border border-amber-200 transition shadow-sm cursor-pointer"
                          @click="openMedicalCertificate(req)"
                        >
                          <svg class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.172 7l-6.586 6.586a2 2 0 102.828 2.828l6.414-6.586a4 4 0 00-5.656-5.656l-6.415 6.585a6 6 0 108.486 8.486L20.5 13" />
                          </svg>
                          Lihat Surat Dokter
                        </button>
                      </div>
                      <div v-if="req.action_note" class="text-[11px] text-gray-400 mt-0.5 italic">
                        Note: {{ req.action_note }}
                      </div>
                    </td>
                    <td class="px-6 py-4 text-center">
                      <span
                        v-if="req.status === 'approved'"
                        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-emerald-50 text-emerald-700 border border-emerald-200"
                      >
                        <svg class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2.5" d="M5 13l4 4L19 7" />
                        </svg>
                        Disetujui
                      </span>
                      <div v-if="req.status === 'approved' && req.approver_name" class="text-[10px] text-gray-400 mt-1">
                        oleh {{ req.approver_name }}
                      </div>
                      <span
                        v-else-if="req.status === 'rejected'"
                        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-rose-50 text-rose-700 border border-rose-200"
                      >
                        <svg class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
                        </svg>
                        Ditolak
                      </span>
                      <span
                        v-else-if="req.status === 'cancelled'"
                        class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-gray-100 text-gray-500 border border-gray-200"
                      >
                        Dibatalkan
                      </span>
                      <span
                        v-else
                        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-full text-xs font-semibold bg-amber-50 text-amber-700 border border-amber-200"
                      >
                        <svg class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                        </svg>
                        Menunggu Leader
                      </span>
                    </td>
                    <td class="px-6 py-4 text-right">
                      <button
                        v-if="req.status === 'pending'"
                        type="button"
                        class="px-3 py-1.5 rounded-lg text-xs font-medium text-rose-600 bg-rose-50 hover:bg-rose-100 border border-rose-200 transition cursor-pointer"
                        @click="cancelLeave(req.id)"
                      >
                        Batalkan
                      </button>
                      <button
                        v-else-if="req.status === 'approved' && req.pdf_payload"
                        type="button"
                        class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold text-blue-700 bg-blue-50 hover:bg-blue-100 border border-blue-200 transition cursor-pointer"
                        @click="openLeavePdfPreview(req.pdf_payload)"
                      >
                        Cetak PDF
                      </button>
                      <span v-else class="text-xs text-gray-400">-</span>
                    </td>
                  </tr>
                  <tr v-if="!data.leave_requests?.length">
                    <td colspan="5" class="px-6 py-12 text-center text-gray-400 text-sm">
                      <svg class="w-12 h-12 text-gray-300 mx-auto mb-3" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                      </svg>
                      Belum ada riwayat pengajuan cuti.
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <!-- Mobile Card View -->
            <div class="md:hidden p-4 space-y-3">
              <div v-for="req in data.leave_requests" :key="req.id" class="rounded-2xl border border-gray-200/80 bg-slate-50 p-4 space-y-3">
                <div class="flex items-start justify-between gap-2 pb-3 border-b border-gray-200/80">
                  <div class="min-w-0">
                    <div class="font-bold text-gray-900 text-sm">
                      {{ formatDateId(req.start_date) }} s/d {{ formatDateId(req.end_date) }}
                    </div>
                    <div class="text-xs text-blue-600 font-semibold mt-0.5">Total: {{ req.total_days }} Hari</div>
                  </div>
                  <div class="shrink-0 text-right">
                    <span
                      class="inline-flex items-center px-2.5 py-1 rounded-full text-[11px] font-semibold border"
                      :class="{
                        'bg-emerald-50 text-emerald-700 border-emerald-200': req.status === 'approved',
                        'bg-rose-50 text-rose-700 border-rose-200': req.status === 'rejected',
                        'bg-gray-100 text-gray-500 border-gray-200': req.status === 'cancelled',
                        'bg-amber-50 text-amber-700 border-amber-200': req.status === 'pending',
                      }"
                    >
                      {{ req.status_label }}
                    </span>
                  </div>
                </div>

                <div class="flex flex-wrap gap-1.5">
                  <span
                    v-for="item in req.items"
                    :key="item.id"
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-medium border"
                    :class="categoryBadgeClass(item.category)"
                  >
                    <span>{{ item.category }}</span>
                    <span class="font-bold">({{ item.days_count }}h)</span>
                    <span v-if="item.note" class="text-[10px] opacity-80 italic font-normal">• {{ truncateText(item.note, 20) }}</span>
                  </span>
                </div>

                <div class="text-xs text-gray-700 leading-relaxed bg-white rounded-xl border border-gray-200/80 p-3 space-y-2">
                  <div>{{ req.reason }}</div>
                  <div v-if="req.medical_certificate_url">
                    <button
                      type="button"
                      class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-[11px] font-semibold text-amber-800 bg-amber-50 hover:bg-amber-100 border border-amber-200 transition shadow-sm cursor-pointer"
                      @click="openMedicalCertificate(req)"
                    >
                      Lihat Surat Dokter
                    </button>
                  </div>
                  <div v-if="req.action_note" class="text-[11px] text-gray-500 italic pt-1 border-t border-gray-100">
                    Catatan: {{ req.action_note }}
                  </div>
                </div>

                <div v-if="req.status === 'pending'" class="pt-1">
                  <button
                    type="button"
                    class="w-full px-3 py-2 rounded-xl text-xs font-semibold text-rose-600 bg-rose-50 hover:bg-rose-100 border border-rose-200 transition cursor-pointer"
                    @click="cancelLeave(req.id)"
                  >
                    Batalkan Pengajuan
                  </button>
                </div>
                <div v-else-if="req.status === 'approved' && req.pdf_payload" class="pt-1">
                  <button
                    type="button"
                    class="w-full px-3 py-2 rounded-xl text-xs font-semibold text-blue-700 bg-blue-50 hover:bg-blue-100 border border-blue-200 transition cursor-pointer"
                    @click="openLeavePdfPreview(req.pdf_payload)"
                  >
                    Cetak / PDF Formulir
                  </button>
                </div>
              </div>
              <div v-if="!data.leave_requests?.length" class="py-12 text-center text-gray-400 text-sm">
                Belum ada riwayat pengajuan cuti.
              </div>
            </div>

            <!-- Pagination -->
            <div v-if="data.total_pages > 1" class="p-4 border-t border-gray-100 flex items-center justify-between text-xs text-gray-500">
              <span>Halaman {{ data.page }} dari {{ data.total_pages }}</span>
              <div class="flex gap-2">
                <button
                  type="button"
                  :disabled="data.page <= 1"
                  class="px-3 py-1.5 rounded-lg border border-gray-200 bg-white text-gray-700 hover:bg-gray-50 disabled:opacity-40 cursor-pointer"
                  @click="fetchLeaves(data.page - 1, selectedPhYear)"
                >
                  Sebelumnya
                </button>
                <button
                  type="button"
                  :disabled="data.page >= data.total_pages"
                  class="px-3 py-1.5 rounded-lg border border-gray-200 bg-white text-gray-700 hover:bg-gray-50 disabled:opacity-40 cursor-pointer"
                  @click="fetchLeaves(data.page + 1, selectedPhYear)"
                >
                  Berikutnya
                </button>
              </div>
            </div>
          </div>
        </div>

        <!-- Right 1 Column: Public Holidays Reference -->
        <div class="lg:col-span-1 space-y-6">
          <PublicHolidaysReference
            :holidays="data.public_holidays || []"
            :available-years="data.available_holiday_years || [selectedPhYear]"
            :selected-year="selectedPhYear"
            :user-religion="auth.user?.religion || ''"
            :show-hint="true"
            @change-year="(yr) => fetchLeaves(1, yr)"
          />
        </div>
      </div>
    </div>

    <!-- MODAL PENGAJUAN CUTI MULTI-KATEGORI -->
    <div v-if="showLeaveModal" class="fixed inset-0 z-50 overflow-y-auto bg-slate-900/60 backdrop-blur-sm p-3 sm:p-6">
      <div class="min-h-full flex items-start sm:items-center justify-center py-6 sm:py-8">
        <div class="bg-white rounded-3xl max-w-2xl w-full shadow-2xl border border-gray-200 overflow-hidden">
          <div class="p-5 sm:p-6 bg-linear-to-r from-blue-600 to-indigo-600 text-white flex items-center justify-between">
            <div>
              <h3 class="text-lg font-bold">Formulir Pengajuan Cuti / Off</h3>
              <p class="text-xs text-blue-100 mt-0.5">Isi rentang utama lalu pecah ke sub-kategori sesuai kebutuhan.</p>
            </div>
            <button type="button" class="text-white/80 hover:text-white p-1 rounded-lg hover:bg-white/10 transition cursor-pointer" @click="showLeaveModal = false">
              <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          <form class="p-6 space-y-6" @submit.prevent="submitLeaveRequest">
            <div v-if="!data?.quota?.can_take_annual_leave" class="p-3.5 rounded-xl bg-amber-50 border border-amber-200 text-amber-800 text-xs flex items-start gap-2.5 leading-relaxed">
              <svg class="w-4 h-4 text-amber-600 shrink-0 mt-0.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
              <div>
                <strong>Informasi Hak Cuti:</strong>
                <template v-if="!data?.quota?.is_eligible">
                  Anda belum memenuhi syarat 1 tahun masa kerja resmi untuk Cuti Tahunan. Pilihan kategori <em>Cuti</em> dialihkan ke <strong>Izin Meninggalkan Tugas</strong>.
                </template>
                <template v-else>
                  Sisa kuota cuti tahunan Anda saat ini adalah 0 hari. Pilihan kategori <em>Cuti</em> dialihkan ke <strong>Izin Meninggalkan Tugas</strong>.
                </template>
              </div>
            </div>

            <!-- 1. Rentang Utama -->
            <div class="p-4 rounded-2xl bg-slate-50 border border-gray-200/80">
              <div class="text-xs font-bold text-gray-700 uppercase tracking-wider mb-3">1. Rentang Pengajuan Utama</div>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label class="block text-xs font-semibold text-gray-700 mb-1.5">Tanggal Mulai Off <span class="text-rose-500">*</span></label>
                  <input
                    v-model="leaveForm.start_date"
                    type="date"
                    required
                    class="w-full px-3.5 py-2.5 rounded-xl border border-gray-300 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 text-gray-800"
                    @change="onMainDateChange"
                  />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-gray-700 mb-1.5">Tanggal Terakhir Off <span class="text-rose-500">*</span></label>
                  <input
                    v-model="leaveForm.end_date"
                    type="date"
                    required
                    class="w-full px-3.5 py-2.5 rounded-xl border border-gray-300 bg-white text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 text-gray-800"
                    @change="onMainDateChange"
                  />
                </div>
              </div>
              <div class="mt-3 flex items-center justify-between text-xs pt-2 border-t border-gray-200">
                <span class="text-gray-500">Durasi total hari off (Minggu libur):</span>
                <span class="font-bold text-blue-600 bg-blue-50 px-2.5 py-0.5 rounded-md border border-blue-200">{{ mainTotalDays }} Hari</span>
              </div>
            </div>

            <!-- 2. Rincian Sub-Rentang -->
            <div class="space-y-3">
              <div class="flex items-center justify-between gap-2">
                <div>
                  <div class="text-xs font-bold text-gray-700 uppercase tracking-wider">2. Rincian Kategori Sub-Rentang</div>
                  <p class="text-[11px] text-gray-500 mt-0.5">Total hari rincian harus sama persis dengan rentang utama (hari Minggu tidak dihitung).</p>
                </div>
                <button
                  type="button"
                  class="px-3 py-1.5 rounded-lg bg-blue-50 text-blue-600 hover:bg-blue-100 text-xs font-semibold flex items-center gap-1 transition cursor-pointer shrink-0"
                  @click="addLeaveItem"
                >
                  <span>+</span> Tambah Kategori
                </button>
              </div>

              <div class="space-y-3">
                <div
                  v-for="(item, idx) in leaveForm.items"
                  :key="idx"
                  class="rounded-2xl border border-gray-200 bg-white p-4 space-y-3 shadow-2xs"
                >
                  <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                    <div>
                      <label class="block text-[11px] font-semibold text-gray-600 mb-1">Mulai</label>
                      <input v-model="item.start_date" type="date" required class="w-full px-3 py-2 rounded-xl border border-gray-300 text-xs text-gray-800" />
                    </div>
                    <div>
                      <label class="block text-[11px] font-semibold text-gray-600 mb-1">Selesai</label>
                      <input v-model="item.end_date" type="date" required class="w-full px-3 py-2 rounded-xl border border-gray-300 text-xs text-gray-800" />
                    </div>
                    <div>
                      <label class="block text-[11px] font-semibold text-gray-600 mb-1">Kategori</label>
                      <select v-model="item.category" class="w-full px-3 py-2 rounded-xl border border-gray-300 text-xs text-gray-800 bg-white">
                        <option v-for="opt in categoryOptions" :key="opt.value" :value="opt.value">{{ opt.label }}</option>
                      </select>
                    </div>
                  </div>
                  <div class="flex items-center gap-2">
                    <input
                      v-model="item.note"
                      type="text"
                      placeholder="Catatan sub-rentang (misal: Tanggal jaga / PH yang ditukar)"
                      class="w-full px-3 py-2 rounded-xl border border-gray-300 text-xs text-gray-800"
                    />
                    <button
                      v-if="leaveForm.items.length > 1"
                      type="button"
                      class="px-3 py-2 rounded-xl text-xs font-semibold text-rose-600 bg-rose-50 hover:bg-rose-100 border border-rose-200 cursor-pointer shrink-0"
                      @click="removeLeaveItem(idx)"
                    >
                      Hapus
                    </button>
                  </div>
                </div>
              </div>

              <div
                :class="[
                  'p-3 rounded-xl text-xs font-medium border flex items-center gap-2',
                  isConsistencyOk
                    ? 'bg-emerald-50 border-emerald-200 text-emerald-700'
                    : 'bg-rose-50 border-rose-200 text-rose-700',
                ]"
              >
                <span>
                  {{
                    isConsistencyOk
                      ? `Rincian valid: Total ${itemsTotalDays} hari kerja sesuai dengan rentang utama.`
                      : `Rincian (${itemsTotalDays} hari) belum sama dengan rentang utama (${mainTotalDays} hari).`
                  }}
                </span>
              </div>
            </div>

            <!-- Live Preview Simulasi Kuota -->
            <div class="p-4 rounded-2xl bg-linear-to-br from-blue-50/80 via-indigo-50/40 to-slate-50 border border-blue-200/80 space-y-3">
              <div class="flex items-center justify-between">
                <div class="flex items-center gap-2">
                  <span class="text-xs font-bold text-gray-800 uppercase tracking-wider">Preview Simulasi Kuota Cuti</span>
                </div>
                <span class="text-[10px] font-semibold text-indigo-700 bg-white px-2.5 py-0.5 rounded-full border border-indigo-200 shadow-xs">
                  Hanya Preview Form
                </span>
              </div>
              <div class="grid grid-cols-3 gap-2 sm:gap-3 text-center">
                <div class="bg-white p-2.5 rounded-xl border border-blue-100 shadow-xs">
                  <span class="text-[10px] font-semibold text-gray-400 block uppercase tracking-wider">Kuota Saat Ini</span>
                  <span class="text-base sm:text-lg font-bold text-gray-900 block mt-0.5">{{ data?.quota?.remaining_days ?? 0 }} <span class="text-[11px] font-normal text-gray-500">Hari</span></span>
                </div>
                <div class="bg-white p-2.5 rounded-xl border border-blue-100 shadow-xs">
                  <span class="text-[10px] font-semibold text-gray-400 block uppercase tracking-wider">Pengurangan Cuti</span>
                  <span class="text-base sm:text-lg font-bold text-rose-600 block mt-0.5">{{ deductedLeaveDays }} <span class="text-[11px] font-normal text-gray-500">Hari</span></span>
                </div>
                <div class="bg-white p-2.5 rounded-xl border border-blue-100 shadow-xs">
                  <span class="text-[10px] font-semibold text-gray-400 block uppercase tracking-wider">Estimasi Sisa</span>
                  <span class="text-base sm:text-lg font-bold text-emerald-600 block mt-0.5">{{ simulatedRemainingDays }} <span class="text-[11px] font-normal text-gray-500">Hari</span></span>
                </div>
              </div>
            </div>

            <!-- Alasan -->
            <div>
              <label class="block text-xs font-semibold text-gray-700 mb-1.5">Alasan / Keterangan Pengajuan <span class="text-rose-500">*</span></label>
              <textarea
                v-model="leaveForm.reason"
                rows="3"
                required
                placeholder="Tuliskan alasan pengajuan cuti/off secara jelas..."
                class="w-full px-3.5 py-2.5 rounded-xl border border-gray-300 text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 text-gray-800"
              ></textarea>
            </div>

            <div class="flex items-center justify-end gap-3 pt-3 border-t border-gray-100">
              <button type="button" class="px-5 py-2.5 rounded-xl text-sm font-semibold text-gray-600 bg-gray-100 hover:bg-gray-200 transition cursor-pointer" @click="showLeaveModal = false">
                Batal
              </button>
              <button
                type="submit"
                :disabled="submitting || !isConsistencyOk"
                class="px-5 py-2.5 rounded-xl text-sm font-semibold text-white bg-blue-600 hover:bg-blue-700 shadow-lg shadow-blue-500/25 transition disabled:opacity-50 disabled:cursor-not-allowed cursor-pointer"
              >
                {{ submitting ? 'Mengirim...' : 'Kirim Pengajuan' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>

    <!-- MODAL PENGAJUAN IZIN SAKIT -->
    <div v-if="showSickModal" class="fixed inset-0 z-50 overflow-y-auto bg-slate-900/60 backdrop-blur-sm p-3 sm:p-6">
      <div class="min-h-full flex items-start sm:items-center justify-center py-6 sm:py-8">
        <div class="bg-white rounded-3xl max-w-xl w-full shadow-2xl border border-gray-200 overflow-hidden">
          <div class="p-5 sm:p-6 bg-linear-to-r from-amber-500 to-orange-500 text-white flex items-center justify-between">
            <div class="flex items-center gap-3">
              <div class="w-10 h-10 rounded-2xl bg-white/20 flex items-center justify-center shadow-inner">
                <svg class="w-5 h-5 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-3-3v6m-7 4h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                </svg>
              </div>
              <div>
                <h3 class="text-lg font-bold">Formulir Izin Sakit</h3>
                <p class="text-xs text-amber-100 mt-0.5">Lampirkan surat dokter resmi untuk pencatatan otomatis absensi.</p>
              </div>
            </div>
            <button type="button" class="text-white/80 hover:text-white p-1 rounded-lg hover:bg-white/10 transition cursor-pointer" @click="showSickModal = false">
              <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          <form class="p-6 space-y-5" @submit.prevent="submitSickLeave">
            <div class="p-3.5 rounded-2xl bg-amber-50/80 border border-amber-200 text-amber-900 text-xs space-y-1.5 leading-relaxed">
              <div class="flex items-center gap-1.5 font-bold text-amber-800">
                <span>Ketentuan Pengajuan Izin Sakit:</span>
              </div>
              <ul class="list-disc list-inside space-y-0.5 text-[11px] text-amber-800/90 pl-1">
                <li><strong>Tidak memotong kuota cuti tahunan</strong> Anda sama sekali.</li>
                <li>Hanya dapat memilih tanggal <strong>hari ini atau masa mendatang</strong>.</li>
                <li>Wajib melampirkan foto / scan dokumen <strong>Surat Keterangan Dokter</strong>.</li>
                <li>Sistem akan <strong>langsung otomatis menerbitkan record absensi</strong> berstatus Sakit.</li>
              </ul>
            </div>

            <div class="p-4 rounded-2xl bg-slate-50 border border-gray-200/80 space-y-3">
              <div class="text-xs font-bold text-gray-700 uppercase tracking-wider">1. Rentang Tanggal Sakit</div>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
                <div>
                  <label class="block text-xs font-semibold text-gray-700 mb-1.5">Mulai Tanggal Sakit <span class="text-rose-500">*</span></label>
                  <input v-model="sickForm.start_date" type="date" :min="new Date().toISOString().slice(0, 10)" required class="w-full px-3.5 py-2.5 rounded-xl border border-gray-300 bg-white text-sm text-gray-800" />
                </div>
                <div>
                  <label class="block text-xs font-semibold text-gray-700 mb-1.5">Sampai Tanggal Sakit <span class="text-rose-500">*</span></label>
                  <input v-model="sickForm.end_date" type="date" :min="sickForm.start_date" required class="w-full px-3.5 py-2.5 rounded-xl border border-gray-300 bg-white text-sm text-gray-800" />
                </div>
              </div>
              <div class="flex items-center justify-between text-xs pt-2 border-t border-gray-200">
                <span class="text-gray-500">Estimasi durasi sakit (Minggu libur):</span>
                <span class="font-bold text-amber-700 bg-amber-50 px-2.5 py-0.5 rounded-md border border-amber-200">{{ sickTotalDays }} Hari</span>
              </div>
            </div>

            <div>
              <label class="block text-xs font-semibold text-gray-700 mb-1.5">Diagnosa / Alasan Sakit <span class="text-rose-500">*</span></label>
              <textarea
                v-model="sickForm.reason"
                rows="2"
                required
                placeholder="Contoh: Demam tinggi, tifus, istirahat rawat jalan sesuai anjuran dokter..."
                class="w-full px-3.5 py-2.5 rounded-xl border border-gray-300 text-sm focus:outline-none focus:ring-2 focus:ring-amber-500 text-gray-800 placeholder-gray-400"
              ></textarea>
            </div>

            <div>
              <label class="block text-xs font-semibold text-gray-700 mb-1.5">Unggah Foto Surat Keterangan Dokter <span class="text-rose-500">*</span></label>
              <label
                v-if="!sickForm.file"
                class="block border-2 border-dashed border-gray-300 hover:border-amber-400 hover:bg-amber-50/30 rounded-2xl p-5 text-center cursor-pointer transition"
              >
                <input type="file" accept="image/jpeg,image/png,image/jpg,application/pdf" class="hidden" @change="onSickFileChange" />
                <div class="w-12 h-12 mx-auto rounded-full bg-amber-50 text-amber-600 flex items-center justify-center mb-2">
                  <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-6 4h6m2 5H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z" />
                  </svg>
                </div>
                <div class="text-xs text-gray-700 font-semibold">Klik untuk memilih atau foto surat dokter</div>
                <p class="text-[11px] text-gray-400 mt-1">Mendukung file JPG, PNG, atau PDF (Maksimal 5MB)</p>
              </label>

              <div v-else class="flex items-center justify-between p-3 rounded-xl bg-slate-50 border border-gray-200">
                <div class="flex items-center gap-3 overflow-hidden">
                  <img v-if="sickForm.previewUrl" :src="sickForm.previewUrl" class="w-12 h-12 rounded-lg object-cover border" alt="Preview" />
                  <div v-else class="w-12 h-12 rounded-lg bg-amber-100 text-amber-700 flex items-center justify-center font-bold text-xs">PDF</div>
                  <div class="overflow-hidden">
                    <div class="text-xs font-semibold text-gray-800 truncate max-w-xs">{{ sickForm.file.name }}</div>
                    <div class="text-[10px] text-gray-400">{{ Math.round(sickForm.file.size / 1024) }} KB</div>
                  </div>
                </div>
                <button type="button" class="p-1.5 rounded-lg text-rose-500 hover:bg-rose-50 text-xs font-medium cursor-pointer" @click="clearSickFile">
                  Ganti
                </button>
              </div>
            </div>

            <div class="flex items-center justify-end gap-3 pt-3 border-t border-gray-100">
              <button type="button" class="px-5 py-2.5 rounded-xl text-sm font-semibold text-gray-600 bg-gray-100 hover:bg-gray-200 transition cursor-pointer" @click="showSickModal = false">
                Batal
              </button>
              <button
                type="submit"
                :disabled="submitting"
                class="px-5 py-2.5 rounded-xl text-sm font-semibold text-white bg-linear-to-r from-amber-500 to-orange-500 hover:from-amber-600 hover:to-orange-600 shadow-lg shadow-amber-500/25 transition disabled:opacity-50 flex items-center gap-2 cursor-pointer"
              >
                {{ submitting ? 'Mengirim...' : 'Kirim Izin Sakit' }}
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>

    <MedicalCertificateModal
      :open="medCertModal.open"
      :url="medCertModal.url"
      :staff-name="medCertModal.staffName"
      :date-range="medCertModal.dateRange"
      :reason="medCertModal.reason"
      @close="medCertModal.open = false"
    />
  </StaffLayout>
</template>
