<script setup>
import { onMounted, ref } from 'vue'
import MedicalCertificateModal from '@/components/MedicalCertificateModal.vue'
import PublicHolidaysReference from '@/components/PublicHolidaysReference.vue'
import VerifyAttendanceModal from '@/components/VerifyAttendanceModal.vue'
import StaffLayout from '@/layouts/StaffLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import {
  categoryBadgeClass,
  extractClaimDate,
  formatDateId,
  formatShortDM,
  truncateText,
} from '@/utils/leaveBadges'
import { openLeavePdfPreview } from '@/utils/leavePdf'

const auth = useAuthStore()

const loading = ref(true)
const submitting = ref(false)
const data = ref(null)
const statusFilter = ref('pending')
const currentPage = ref(1)
const selectedPhYear = ref(new Date().getFullYear())
const errorMessage = ref('')
const successMessage = ref('')

// Approve / Reject Modal
const actionModal = ref({
  open: false,
  mode: 'approve',
  request: null,
  note: '',
})

// Medical Certificate Modal
const medCertModal = ref({
  open: false,
  url: '',
  staffName: '',
  dateRange: '',
  reason: '',
})

// Verify Attendance Modal
const verifyModal = ref({
  open: false,
  userId: null,
  staffName: '',
  prefillDate: '',
})

// Sidebar Verify Attendance Widget
const verifyForm = ref({
  user_id: '',
  date: new Date().toISOString().slice(0, 10),
})
const verifyLoading = ref(false)
const verifyResult = ref(null)

function openVerifyModal(req, explicitDate = '') {
  let detected = explicitDate
  if (!detected && Array.isArray(req.items)) {
    for (const it of req.items) {
      detected = extractClaimDate(it.note, req.reason)
      if (detected) break
    }
  }
  verifyModal.value = {
    open: true,
    userId: req.user_id,
    staffName: req.user_name,
    prefillDate: detected,
  }
}

function openMedicalCertificate(req) {
  medCertModal.value = {
    open: true,
    url: req.medical_certificate_url,
    staffName: req.user_name || 'Staf',
    dateRange: `${formatDateId(req.start_date)} - ${formatDateId(req.end_date)}`,
    reason: req.reason || '-',
  }
}

function initials(name) {
  if (!name) return 'ST'
  return name.slice(0, 2).toUpperCase()
}

async function fetchTeamLeaves(page = currentPage.value, phYear = selectedPhYear.value) {
  errorMessage.value = ''
  try {
    const res = await apiRequest(
      `/supervisor/leaves?status=${statusFilter.value}&page=${page}&ph_year=${phYear}`,
      { token: auth.token },
    )
    data.value = res.data
    currentPage.value = res.data.page
    selectedPhYear.value = res.data.ph_year
    if (!verifyForm.value.user_id && res.data.department_users?.length) {
      verifyForm.value.user_id = res.data.department_users[0].id
    }
  } catch (err) {
    errorMessage.value = err.message || 'Gagal memuat pengajuan tim.'
  } finally {
    loading.value = false
  }
}

function openActionModal(mode, req) {
  actionModal.value = {
    open: true,
    mode,
    request: req,
    note: '',
  }
}

async function submitAction() {
  if (!actionModal.value.request) return
  submitting.value = true
  errorMessage.value = ''
  successMessage.value = ''
  try {
    const id = actionModal.value.request.id
    const endpoint =
      actionModal.value.mode === 'approve'
        ? `/supervisor/leaves/${id}/approve`
        : `/supervisor/leaves/${id}/reject`

    const res = await apiRequest(endpoint, {
      method: 'POST',
      token: auth.token,
      body: { action_note: actionModal.value.note },
    })

    actionModal.value.open = false
    successMessage.value = res.message
    await fetchTeamLeaves(currentPage.value, selectedPhYear.value)
  } catch (err) {
    errorMessage.value = err.message || 'Gagal memproses keputusan.'
  } finally {
    submitting.value = false
  }
}

async function checkStaffAttendance() {
  if (!verifyForm.value.user_id || !verifyForm.value.date) return
  verifyLoading.value = true
  verifyResult.value = null
  errorMessage.value = ''
  try {
    const res = await apiRequest(
      `/supervisor/leaves/verify-attendance?user_id=${verifyForm.value.user_id}&date=${verifyForm.value.date}`,
      { token: auth.token },
    )
    verifyResult.value = res.data
  } catch (err) {
    errorMessage.value = err.message || 'Gagal memverifikasi presensi staf.'
  } finally {
    verifyLoading.value = false
  }
}

onMounted(() => {
  fetchTeamLeaves(1, selectedPhYear.value)
})
</script>

<template>
  <StaffLayout>
    <!-- Header Section -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
      <div>
        <div class="flex items-center gap-2 mb-1">
          <span class="inline-flex items-center px-2 py-0.5 rounded text-xs font-bold bg-amber-100 text-amber-800 border border-amber-200">
            <svg class="w-3.5 h-3.5 mr-1 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m5.618-4.016A11.955 11.955 0 0112 2.944a11.955 11.955 0 01-8.618 3.04A12.02 12.02 0 003 9c0 5.591 3.824 10.29 9 11.622 5.176-1.332 9-6.03 9-11.622 0-1.042-.133-2.052-.382-3.016z" />
            </svg>
            Hak Akses Atasan
          </span>
          <span class="text-xs text-gray-500">Departemen: <strong>{{ auth.user?.department || '-' }}</strong></span>
        </div>
        <h1 class="text-2xl sm:text-3xl font-bold text-gray-900">
          <span class="inline-flex items-center gap-2.5">
            Persetujuan Cuti &amp; Off Tim
            <svg class="w-7 h-7 text-blue-600 inline-block" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5H7a2 2 0 00-2 2v12a2 2 0 002 2h10a2 2 0 002-2V7a2 2 0 00-2-2h-2M9 5a2 2 0 002 2h2a2 2 0 002-2M9 5a2 2 0 012-2h2a2 2 0 012 2m-6 9l2 2 4-4" />
            </svg>
          </span>
        </h1>
        <p class="text-gray-500 text-sm mt-0.5">Tinjau dan setujui permohonan cuti, tukar off, dan hari libur staf departemen Anda.</p>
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

    <!-- Filter Status Tabs -->
    <div class="flex items-center gap-2 mb-6 border-b border-gray-200 pb-3 overflow-x-auto text-xs sm:text-sm whitespace-nowrap">
      <button
        v-for="tab in [
          { key: 'pending', label: 'Menunggu Review' },
          { key: 'approved', label: 'Disetujui' },
          { key: 'rejected', label: 'Ditolak' },
          { key: 'all', label: 'Semua Riwayat' },
        ]"
        :key="tab.key"
        type="button"
        :class="[
          'shrink-0 px-3.5 sm:px-4 py-2 rounded-xl font-medium transition flex items-center gap-2 cursor-pointer',
          statusFilter === tab.key
            ? 'bg-blue-600 text-white shadow-sm'
            : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100',
        ]"
        @click="statusFilter = tab.key; fetchTeamLeaves(1, selectedPhYear)"
      >
        <span>{{ tab.label }}</span>
        <span
          v-if="tab.key === 'pending' && data?.pending_count > 0"
          :class="[
            'px-1.5 py-0.5 text-xs font-bold rounded-full',
            statusFilter === 'pending' ? 'bg-white text-blue-600' : 'bg-rose-500 text-white',
          ]"
        >
          {{ data.pending_count }}
        </span>
      </button>
    </div>

    <div v-if="loading" class="bg-white border border-gray-200/80 rounded-2xl p-8 text-center text-sm text-gray-500 shadow-sm">
      Memuat pengajuan tim...
    </div>

    <div v-else-if="data" class="grid grid-cols-1 lg:grid-cols-4 gap-8">
      <!-- Left 3 Columns -->
      <div class="lg:col-span-3 space-y-4">
        <!-- Desktop Table View -->
        <div class="hidden md:block bg-white border border-gray-200/80 rounded-2xl shadow-sm overflow-hidden">
          <div class="overflow-x-auto">
            <table class="w-full text-left border-collapse">
              <thead>
                <tr class="border-b border-gray-100 bg-gray-50/50 text-gray-500 text-xs uppercase font-semibold tracking-wider">
                  <th class="px-4 py-3.5">Staf</th>
                  <th class="px-4 py-3.5">Rentang &amp; Kategori</th>
                  <th class="px-4 py-3.5">Alasan &amp; Lampiran</th>
                  <th class="px-4 py-3.5 text-center">Status</th>
                  <th class="px-4 py-3.5 text-right">Aksi</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-100 text-sm">
                <tr v-for="req in data.requests" :key="req.id" class="hover:bg-slate-50/70 transition align-top">
                  <td class="px-4 py-3.5 whitespace-nowrap">
                    <div class="flex items-center gap-2.5">
                      <div class="w-8 h-8 rounded-lg bg-linear-to-br from-blue-500 to-indigo-600 text-white flex items-center justify-center font-bold text-xs shrink-0">
                        {{ initials(req.user_name) }}
                      </div>
                      <div>
                        <div class="font-bold text-gray-900 text-xs">{{ req.user_name }}</div>
                        <div class="text-[11px] text-gray-500">{{ req.user_position || 'Staff' }}</div>
                      </div>
                    </div>
                  </td>
                  <td class="px-4 py-3.5">
                    <div class="font-semibold text-gray-900 text-xs whitespace-nowrap">
                      {{ formatDateId(req.start_date) }} s/d {{ formatDateId(req.end_date) }}
                    </div>
                    <div class="text-[11px] text-blue-600 font-semibold mt-0.5 mb-2">{{ req.total_days }} Hari</div>
                    <div class="flex flex-wrap gap-1 max-w-xs">
                      <span
                        v-for="item in req.items"
                        :key="item.id"
                        class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] font-medium border"
                        :class="categoryBadgeClass(item.category)"
                      >
                        <span>{{ item.category }}</span>
                        <span class="font-bold">({{ item.days_count }}h)</span>
                        <span v-if="item.note" class="text-[10px] opacity-80 italic font-normal">• {{ truncateText(item.note, 18) }}</span>
                        <button
                          v-if="item.category === 'Tukar PH'"
                          type="button"
                          class="ml-1 px-1.5 py-0.5 rounded bg-indigo-600 hover:bg-indigo-700 text-white text-[10px] font-semibold cursor-pointer"
                          title="Cek presensi pada tanggal klaim Tukar Off"
                          @click="openVerifyModal(req, extractClaimDate(item.note, req.reason))"
                        >
                          Cek
                        </button>
                      </span>
                    </div>
                  </td>
                  <td class="px-4 py-3.5 max-w-xs">
                    <div class="text-xs text-gray-700 leading-relaxed">{{ req.reason }}</div>
                    <div v-if="req.medical_certificate_url" class="mt-1.5">
                      <button
                        type="button"
                        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] font-semibold text-amber-900 bg-amber-100 hover:bg-amber-200 border border-amber-300 transition cursor-pointer"
                        @click="openMedicalCertificate(req)"
                      >
                        Surat Dokter
                      </button>
                    </div>
                    <div v-if="req.action_note" class="text-[11px] text-gray-500 mt-1 italic">
                      Catatan: {{ req.action_note }}
                      <span v-if="req.approver_name"> · {{ req.approver_name }}</span>
                    </div>
                  </td>
                  <td class="px-4 py-3.5 text-center whitespace-nowrap">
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
                  </td>
                  <td class="px-4 py-3.5 text-right whitespace-nowrap">
                    <div v-if="req.status === 'pending'" class="flex flex-col items-end gap-1.5">
                      <div class="flex items-center gap-1.5">
                        <button
                          type="button"
                          class="px-3 py-1.5 rounded-lg text-xs font-semibold text-white bg-emerald-600 hover:bg-emerald-700 transition cursor-pointer"
                          @click="openActionModal('approve', req)"
                        >
                          Setujui
                        </button>
                        <button
                          type="button"
                          class="px-3 py-1.5 rounded-lg text-xs font-semibold text-rose-600 bg-rose-50 hover:bg-rose-100 border border-rose-200 transition cursor-pointer"
                          @click="openActionModal('reject', req)"
                        >
                          Tolak
                        </button>
                      </div>
                      <button
                        type="button"
                        class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] font-semibold text-indigo-700 bg-indigo-50 hover:bg-indigo-100 border border-indigo-200 transition cursor-pointer"
                        @click="openVerifyModal(req)"
                      >
                        Verifikasi Presensi
                      </button>
                    </div>
                    <button
                      v-else-if="req.status === 'approved' && req.pdf_payload"
                      type="button"
                      class="inline-flex items-center gap-1 px-3 py-1.5 rounded-lg text-xs font-semibold text-blue-700 bg-blue-50 hover:bg-blue-100 border border-blue-200 transition cursor-pointer"
                      @click="openLeavePdfPreview(req.pdf_payload)"
                    >
                      Cetak PDF
                    </button>
                    <span v-else class="text-xs text-gray-400">-</span>
                  </td>
                </tr>
                <tr v-if="!data.requests?.length">
                  <td colspan="5" class="px-6 py-12 text-center text-gray-400 text-sm">
                    Tidak ada pengajuan cuti pada filter ini.
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Mobile Card View -->
        <div class="md:hidden space-y-4">
          <div
            v-for="req in data.requests"
            :key="req.id"
            class="bg-white border border-gray-200/80 rounded-2xl p-4 sm:p-6 shadow-xs"
          >
            <div class="flex items-start justify-between gap-3 pb-3.5 border-b border-gray-100">
              <div class="flex items-center gap-3 min-w-0">
                <div class="w-10 h-10 rounded-xl bg-linear-to-br from-blue-500 to-indigo-600 text-white flex items-center justify-center font-bold text-sm shadow-xs shrink-0">
                  {{ initials(req.user_name) }}
                </div>
                <div class="min-w-0">
                  <h3 class="text-sm font-bold text-gray-900 truncate">{{ req.user_name }}</h3>
                  <p class="text-[11px] text-gray-500 truncate mt-0.5">{{ req.user_position || 'Staff' }}</p>
                </div>
              </div>
              <span
                class="shrink-0 inline-flex items-center px-2.5 py-1 rounded-full text-[11px] font-semibold border"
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

            <div class="py-3.5 space-y-3">
              <div class="bg-slate-50 border border-slate-200/70 rounded-xl p-3 flex items-center justify-between gap-2.5">
                <div class="min-w-0">
                  <span class="text-[10px] font-bold text-gray-400 uppercase tracking-wider block">Rentang Pengajuan</span>
                  <span class="text-xs font-bold text-gray-900 block mt-0.5">
                    {{ formatDateId(req.start_date) }} s/d {{ formatDateId(req.end_date) }}
                  </span>
                </div>
                <span class="shrink-0 px-2.5 py-1 rounded-lg bg-blue-50 text-blue-700 font-bold text-xs border border-blue-200/80">
                  {{ req.total_days }} Hari
                </span>
              </div>

              <div class="space-y-1.5">
                <span class="text-[10px] font-bold text-gray-400 uppercase tracking-wider block">Rincian Kategori:</span>
                <div
                  v-for="item in req.items"
                  :key="item.id"
                  class="px-3 py-2 rounded-xl border text-xs flex items-center justify-between gap-2"
                  :class="categoryBadgeClass(item.category)"
                >
                  <div class="flex items-center gap-2 flex-wrap min-w-0">
                    <span class="font-bold">{{ item.category }}</span>
                    <span class="text-[11px] opacity-75">({{ formatShortDM(item.start_date) }} - {{ formatShortDM(item.end_date) }})</span>
                    <span class="px-1.5 py-0.5 rounded bg-white/70 text-[10px] font-bold">{{ item.days_count }} hr</span>
                    <span v-if="item.note" class="text-[10px] italic bg-black/5 px-2 py-0.5 rounded-md text-gray-700">Note: {{ item.note }}</span>
                  </div>
                  <button
                    v-if="item.category === 'Tukar PH'"
                    type="button"
                    class="shrink-0 px-2.5 py-1 rounded-lg bg-indigo-600 text-white text-[11px] font-semibold cursor-pointer"
                    @click="openVerifyModal(req, extractClaimDate(item.note, req.reason))"
                  >
                    Cek Presensi
                  </button>
                </div>
              </div>

              <div class="p-3 rounded-xl bg-slate-50 border border-slate-200/70 text-xs space-y-2">
                <span class="text-[10px] font-bold text-gray-400 uppercase tracking-wider block">Alasan Pengajuan:</span>
                <p class="text-gray-800 font-medium leading-relaxed">{{ req.reason }}</p>
                <div v-if="req.medical_certificate_url" class="pt-2 border-t border-slate-200/60 flex items-center justify-between">
                  <span class="text-[11px] text-gray-500">Surat Dokter Terlampir</span>
                  <button
                    type="button"
                    class="px-3 py-1.5 rounded-lg text-xs font-semibold text-amber-900 bg-amber-100 border border-amber-300 cursor-pointer"
                    @click="openMedicalCertificate(req)"
                  >
                    Lihat Dokumen
                  </button>
                </div>
              </div>
            </div>

            <div v-if="req.status === 'pending'" class="pt-3.5 border-t border-gray-100 flex flex-col gap-2">
              <button
                type="button"
                class="w-full py-2.5 rounded-xl text-xs font-semibold text-white bg-emerald-600 hover:bg-emerald-700 shadow-md shadow-emerald-500/20 cursor-pointer"
                @click="openActionModal('approve', req)"
              >
                Setujui Pengajuan
              </button>
              <button
                type="button"
                class="w-full py-2.5 rounded-xl text-xs font-semibold text-rose-600 bg-rose-50 hover:bg-rose-100 border border-rose-200 cursor-pointer"
                @click="openActionModal('reject', req)"
              >
                Tolak
              </button>
              <button
                type="button"
                class="w-full py-2.5 rounded-xl text-xs font-semibold text-indigo-700 bg-indigo-50 hover:bg-indigo-100 border border-indigo-200 cursor-pointer"
                @click="openVerifyModal(req)"
              >
                Verifikasi Presensi
              </button>
            </div>
            <div v-else-if="req.status === 'approved' && req.pdf_payload" class="pt-3.5 border-t border-gray-100">
              <button
                type="button"
                class="w-full py-2.5 rounded-xl text-xs font-semibold text-blue-700 bg-blue-50 border border-blue-200 cursor-pointer"
                @click="openLeavePdfPreview(req.pdf_payload)"
              >
                Cetak / PDF Formulir
              </button>
            </div>
          </div>

          <div v-if="!data.requests?.length" class="bg-white border border-gray-200/80 rounded-2xl p-12 text-center text-gray-400 text-sm">
            Tidak ada pengajuan cuti pada filter ini.
          </div>
        </div>

        <!-- Pagination -->
        <div v-if="data.total_pages > 1" class="flex items-center justify-between text-xs text-gray-500 pt-2">
          <span>Halaman {{ data.page }} dari {{ data.total_pages }}</span>
          <div class="flex gap-2">
            <button
              type="button"
              :disabled="data.page <= 1"
              class="px-3 py-1.5 rounded-lg border border-gray-200 bg-white text-gray-700 disabled:opacity-40 cursor-pointer"
              @click="fetchTeamLeaves(data.page - 1, selectedPhYear)"
            >
              Sebelumnya
            </button>
            <button
              type="button"
              :disabled="data.page >= data.total_pages"
              class="px-3 py-1.5 rounded-lg border border-gray-200 bg-white text-gray-700 disabled:opacity-40 cursor-pointer"
              @click="fetchTeamLeaves(data.page + 1, selectedPhYear)"
            >
              Berikutnya
            </button>
          </div>
        </div>
      </div>

      <!-- Right 1 Column: Widget Verifikasi Tukar Off & Referensi PH -->
      <div class="lg:col-span-1 space-y-6">
        <div class="bg-white border border-gray-200/80 rounded-2xl p-5 shadow-sm">
          <div class="flex items-center gap-2.5 mb-3 pb-3 border-b border-gray-100">
            <span class="w-8 h-8 rounded-xl bg-indigo-50 border border-indigo-200 text-indigo-600 flex items-center justify-center shadow-xs shrink-0">
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
              </svg>
            </span>
            <div>
              <h3 class="text-sm font-bold text-gray-900">Verifikasi Tukar Off</h3>
              <p class="text-[11px] text-gray-500">Cek kehadiran fisik staf di tanggal tertentu</p>
            </div>
          </div>

          <form class="space-y-3.5" @submit.prevent="checkStaffAttendance">
            <div>
              <label class="block text-[11px] font-semibold text-gray-700 mb-1">Pilih Staf Tim</label>
              <select v-model="verifyForm.user_id" required class="w-full px-3 py-2 rounded-xl border border-gray-300 text-xs focus:ring-2 focus:ring-indigo-500 focus:outline-none bg-white text-gray-800">
                <option value="">-- Pilih Staf Tim --</option>
                <option v-for="u in data.department_users" :key="u.id" :value="u.id">{{ u.name }}</option>
              </select>
            </div>

            <div>
              <label class="block text-[11px] font-semibold text-gray-700 mb-1">Tanggal Masuk yang Diklaim</label>
              <input v-model="verifyForm.date" type="date" required class="w-full px-3 py-2 rounded-xl border border-gray-300 text-xs focus:ring-2 focus:ring-indigo-500 focus:outline-none bg-white text-gray-800" />
            </div>

            <button
              type="submit"
              :disabled="verifyLoading"
              class="w-full py-2.5 px-4 rounded-xl bg-linear-to-r from-indigo-600 to-blue-600 hover:from-indigo-700 hover:to-blue-700 text-white text-xs font-semibold shadow-md shadow-indigo-500/20 transition flex items-center justify-center gap-1.5 cursor-pointer disabled:opacity-50"
            >
              {{ verifyLoading ? 'Memeriksa...' : 'Cek Presensi Staf' }}
            </button>
          </form>

          <div v-if="verifyResult" class="mt-4 pt-3 border-t border-gray-100 space-y-2.5">
            <div
              :class="[
                'p-3 rounded-xl border text-xs font-bold',
                verifyResult.is_physical_present
                  ? 'bg-emerald-50 border-emerald-200 text-emerald-800'
                  : verifyResult.raw_records_count > 0
                    ? 'bg-amber-50 border-amber-200 text-amber-800'
                    : 'bg-rose-50 border-rose-200 text-rose-800',
              ]"
            >
              {{ verifyResult.is_physical_present ? `Terverifikasi Hadir (${verifyResult.total_taps}x tap)` : verifyResult.raw_records_count > 0 ? 'Tercatat Izin / Ketidakhadiran' : 'Tidak Ada Presensi Masuk' }}
            </div>
            <div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80 text-[11px] space-y-1 text-gray-700">
              <div><span class="font-semibold text-gray-800">Tanggal:</span> {{ verifyResult.formatted_date }}</div>
              <div v-if="verifyResult.first_in"><span class="font-semibold text-gray-800">Jam Masuk:</span> <strong class="text-emerald-700">{{ verifyResult.first_in }} WITA</strong></div>
              <div v-if="verifyResult.last_out"><span class="font-semibold text-gray-800">Jam Pulang:</span> <strong class="text-blue-700">{{ verifyResult.last_out }} WITA</strong></div>
              <div v-if="verifyResult.location || verifyResult.device"><span class="font-semibold text-gray-800">Lokasi:</span> {{ verifyResult.location || verifyResult.device }}</div>
              <div v-if="verifyResult.is_holiday" class="text-rose-600 font-bold">Libur Nasional: {{ verifyResult.holiday_name }}</div>
            </div>
          </div>
        </div>

        <PublicHolidaysReference
          :holidays="data.public_holidays || []"
          :available-years="data.available_holiday_years || [selectedPhYear]"
          :selected-year="selectedPhYear"
          subtitle="Acuan hari libur resmi atasan"
          @change-year="(yr) => fetchTeamLeaves(1, yr)"
        />
      </div>
    </div>

    <!-- Approve / Reject Modal -->
    <div v-if="actionModal.open" class="fixed inset-0 z-50 overflow-y-auto bg-slate-900/60 backdrop-blur-sm p-4">
      <div class="min-h-full flex items-start sm:items-center justify-center py-6 sm:py-8">
        <div class="bg-white rounded-2xl max-w-md w-full shadow-2xl border border-gray-200 overflow-hidden">
          <div :class="['p-5 text-white flex items-center justify-between', actionModal.mode === 'approve' ? 'bg-emerald-600' : 'bg-rose-600']">
            <div>
              <h3 class="text-base font-bold">{{ actionModal.mode === 'approve' ? 'Setujui Pengajuan Cuti' : 'Tolak Pengajuan Cuti' }}</h3>
              <p :class="['text-xs mt-0.5', actionModal.mode === 'approve' ? 'text-emerald-100' : 'text-rose-100']">
                {{ actionModal.mode === 'approve' ? `Persetujuan permohonan staf: ${actionModal.request?.user_name}` : `Penolakan permohonan staf: ${actionModal.request?.user_name}` }}
              </p>
            </div>
            <button type="button" class="text-white/80 hover:text-white p-1 rounded-lg cursor-pointer" @click="actionModal.open = false">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>

          <form class="p-5 space-y-4" @submit.prevent="submitAction">
            <div v-if="actionModal.mode === 'approve'" class="p-3 bg-emerald-50 border border-emerald-100 rounded-xl text-xs text-emerald-800">
              Record absensi otomatis akan diterbitkan sesuai jadwal cuti staf setelah disetujui.
            </div>
            <div>
              <label class="block text-xs font-semibold text-gray-700 mb-1.5">
                {{ actionModal.mode === 'approve' ? 'Catatan Persetujuan' : 'Alasan Penolakan' }} <span class="text-rose-500">*</span>
              </label>
              <textarea
                v-model="actionModal.note"
                rows="3"
                required
                :placeholder="actionModal.mode === 'approve' ? 'Wajib diisi (Contoh: Disetujui, pastikan pekerjaan di-handover)...' : 'Contoh: Jadwal operasional tim sedang padat...'"
                class="w-full px-3.5 py-2.5 rounded-xl border border-gray-300 text-sm focus:outline-none focus:ring-2 text-gray-800"
                :class="actionModal.mode === 'approve' ? 'focus:ring-emerald-500' : 'focus:ring-rose-500'"
              ></textarea>
            </div>

            <div class="flex items-center justify-end gap-2.5 pt-2">
              <button type="button" class="px-4 py-2 rounded-xl text-xs font-semibold text-gray-600 bg-gray-100 hover:bg-gray-200 cursor-pointer" @click="actionModal.open = false">
                Batal
              </button>
              <button
                type="submit"
                :disabled="submitting"
                :class="[
                  'px-4 py-2 rounded-xl text-xs font-semibold text-white shadow-md cursor-pointer disabled:opacity-50',
                  actionModal.mode === 'approve'
                    ? 'bg-emerald-600 hover:bg-emerald-700 shadow-emerald-500/20'
                    : 'bg-rose-600 hover:bg-rose-700 shadow-rose-500/20',
                ]"
              >
                {{ submitting ? 'Memproses...' : actionModal.mode === 'approve' ? 'Konfirmasi Setujui' : 'Konfirmasi Tolak' }}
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

    <VerifyAttendanceModal
      :open="verifyModal.open"
      :user-id="verifyModal.userId"
      :staff-name="verifyModal.staffName"
      :prefill-date="verifyModal.prefillDate"
      @close="verifyModal.open = false"
    />
  </StaffLayout>
</template>
