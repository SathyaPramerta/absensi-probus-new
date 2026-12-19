<script setup>
import { computed, onMounted, ref } from 'vue'
import MedicalCertificateModal from '@/components/MedicalCertificateModal.vue'
import VerifyAttendanceModal from '@/components/VerifyAttendanceModal.vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { adminLeaveCategoryStyle } from '@/utils/deptColors'
import { extractClaimDate, formatDateId, truncateText } from '@/utils/leaveBadges'
import { openLeavePdfPreview } from '@/utils/leavePdf'

const auth = useAuthStore()
const data = ref(null)
const loading = ref(true)
const error = ref('')
const page = ref(1)

const currentYear = new Date().getFullYear()
const yearOptions = computed(() => {
  const list = []
  for (let y = currentYear + 1; y >= 2024; y--) list.push(y)
  return list
})

const monthNames = [
  'Januari',
  'Februari',
  'Maret',
  'April',
  'Mei',
  'Juni',
  'Juli',
  'Agustus',
  'September',
  'Oktober',
  'November',
  'Desember',
]

const filters = ref({
  department_id: '',
  status: '',
  year: currentYear,
  month: '',
  search: '',
  filter_prorata: false,
})

const hasFilters = computed(
  () =>
    !!(
      filters.value.department_id ||
      filters.value.status ||
      filters.value.month ||
      filters.value.search ||
      filters.value.filter_prorata
    ),
)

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
    staffName: lr.user_name || 'Staf',
    dateRange: `${formatDateId(lr.start_date)} - ${formatDateId(lr.end_date)}`,
    reason: lr.reason || '-',
  }
}

const verifyModal = ref({
  open: false,
  userId: null,
  staffName: '',
  prefillDate: '',
})

function openVerifyModal(lr, item) {
  verifyModal.value = {
    open: true,
    userId: lr.user_id,
    staffName: lr.user_name || 'Staf',
    prefillDate: extractClaimDate(item?.note, lr.reason),
  }
}

async function load(p = page.value) {
  error.value = ''
  try {
    const q = new URLSearchParams()
    q.set('page', String(p))
    if (filters.value.department_id) q.set('department_id', filters.value.department_id)
    if (filters.value.status) q.set('status', filters.value.status)
    if (filters.value.year) q.set('year', String(filters.value.year))
    if (filters.value.month) q.set('month', String(filters.value.month))
    if (filters.value.search) q.set('search', filters.value.search)
    if (filters.value.filter_prorata) q.set('filter_prorata', '1')

    const res = await apiRequest(`/admin/leaves?${q.toString()}`, { token: auth.token })
    data.value = res.data
    page.value = res.data.page
  } catch (err) {
    error.value = err.message || 'Gagal memuat data cuti.'
  } finally {
    loading.value = false
  }
}

function resetFilters() {
  filters.value = {
    department_id: '',
    status: '',
    year: currentYear,
    month: '',
    search: '',
    filter_prorata: false,
  }
  load(1)
}

function toggleProrata() {
  filters.value.filter_prorata = !filters.value.filter_prorata
  load(1)
}

onMounted(() => load(1))
</script>

<template>
  <AdminLayout>
    <!-- Header Section -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
      <div>
        <h1 class="text-2xl sm:text-3xl font-bold text-white mb-2">
          Data Pengajuan Cuti Staf 🏖️
        </h1>
        <p class="text-gray-400 text-sm sm:text-base">
          Monitoring seluruh riwayat pengajuan cuti, tukar off, dan cuti prorata/izin dinas sebagai referensi payroll.
        </p>
      </div>
    </div>

    <div v-if="error" class="mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm">
      {{ error }}
    </div>

    <!-- Stats Cards -->
    <div v-if="data?.stats" class="grid grid-cols-2 lg:grid-cols-4 gap-4 sm:gap-6 mb-8">
      <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 shadow-xl">
        <span class="text-xs font-semibold text-gray-400 uppercase tracking-wider block mb-1">Total Pengajuan ({{ data.year }})</span>
        <div class="text-2xl sm:text-3xl font-bold text-white">{{ data.stats.total }}</div>
        <span class="text-[11px] text-gray-500 mt-1 block">Seluruh departemen</span>
      </div>

      <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 shadow-xl">
        <span class="text-xs font-semibold text-gray-400 uppercase tracking-wider block mb-1">Disetujui Leader</span>
        <div class="text-2xl sm:text-3xl font-bold text-emerald-400">{{ data.stats.approved }}</div>
        <span class="text-[11px] text-gray-500 mt-1 block">Telah tercatat di absensi</span>
      </div>

      <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 shadow-xl">
        <span class="text-xs font-semibold text-gray-400 uppercase tracking-wider block mb-1">Menunggu Review</span>
        <div class="text-2xl sm:text-3xl font-bold text-amber-400">{{ data.stats.pending }}</div>
        <span class="text-[11px] text-gray-500 mt-1 block">Proses di atasan</span>
      </div>

      <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 shadow-xl">
        <span class="text-xs font-semibold text-gray-400 uppercase tracking-wider block mb-1">Cuti Prorata / Izin Tugas</span>
        <div class="text-2xl sm:text-3xl font-bold text-cyan-400">{{ data.stats.prorata_duty }}</div>
        <span class="text-[11px] text-cyan-400/80 mt-1 block">ℹ️ Acuan potongan payroll</span>
      </div>
    </div>

    <!-- Filter Bar -->
    <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-4 sm:p-5 mb-6 shadow-xl">
      <form class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-6 gap-3" @submit.prevent="load(1)">
        <div>
          <label class="block text-xs font-semibold text-gray-400 mb-1">Tahun</label>
          <select v-model="filters.year" class="w-full px-3 py-2 rounded-xl bg-slate-900 border border-white/10 text-white text-xs focus:outline-none focus:border-emerald-500" @change="load(1)">
            <option v-for="y in yearOptions" :key="y" :value="y">Tahun {{ y }}</option>
          </select>
        </div>

        <div>
          <label class="block text-xs font-semibold text-gray-400 mb-1">Bulan</label>
          <select v-model="filters.month" class="w-full px-3 py-2 rounded-xl bg-slate-900 border border-white/10 text-white text-xs focus:outline-none focus:border-emerald-500" @change="load(1)">
            <option value="">Semua Bulan</option>
            <option v-for="(mLabel, idx) in monthNames" :key="idx + 1" :value="idx + 1">{{ mLabel }}</option>
          </select>
        </div>

        <div>
          <label class="block text-xs font-semibold text-gray-400 mb-1">Departemen</label>
          <select v-model="filters.department_id" class="w-full px-3 py-2 rounded-xl bg-slate-900 border border-white/10 text-white text-xs focus:outline-none focus:border-emerald-500" @change="load(1)">
            <option value="">Semua Departemen</option>
            <option v-for="d in data?.departments" :key="d.id" :value="d.id">{{ d.name }}</option>
          </select>
        </div>

        <div>
          <label class="block text-xs font-semibold text-gray-400 mb-1">Status</label>
          <select v-model="filters.status" class="w-full px-3 py-2 rounded-xl bg-slate-900 border border-white/10 text-white text-xs focus:outline-none focus:border-emerald-500" @change="load(1)">
            <option value="">Semua Status</option>
            <option value="approved">Disetujui</option>
            <option value="pending">Menunggu Review</option>
            <option value="rejected">Ditolak</option>
            <option value="cancelled">Dibatalkan</option>
          </select>
        </div>

        <div>
          <label class="block text-xs font-semibold text-gray-400 mb-1">Cari Staf</label>
          <input
            v-model="filters.search"
            type="text"
            placeholder="Nama staf..."
            class="w-full px-3 py-2 rounded-xl bg-slate-900 border border-white/10 text-white text-xs focus:outline-none focus:border-emerald-500 placeholder-gray-500"
          />
        </div>

        <div class="flex items-end gap-2">
          <button type="submit" class="w-full px-4 py-2 rounded-xl bg-emerald-500 hover:bg-emerald-600 text-white text-xs font-semibold shadow-md transition cursor-pointer">
            Filter
          </button>
          <button
            v-if="hasFilters"
            type="button"
            class="px-3 py-2 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:bg-rose-500 hover:text-white text-xs font-semibold transition cursor-pointer"
            @click="resetFilters"
          >
            Reset
          </button>
        </div>
      </form>

      <div class="mt-3 pt-3 border-t border-white/5 flex items-center gap-2">
        <button
          type="button"
          :class="[
            'inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold transition cursor-pointer',
            filters.filter_prorata
              ? 'bg-cyan-500 text-slate-950 font-bold'
              : 'bg-cyan-500/10 text-cyan-400 border border-cyan-500/20 hover:bg-cyan-500/20',
          ]"
          @click="toggleProrata"
        >
          <span>ℹ️</span>
          <span>{{ filters.filter_prorata ? 'Menampilkan: Khusus Cuti Prorata / Izin Tugas' : 'Tampilkan Khusus Acuan Payroll (Cuti Prorata)' }}</span>
        </button>
      </div>
    </div>

    <!-- Data Table -->
    <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl overflow-hidden shadow-xl mb-6">
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse whitespace-nowrap">
          <thead>
            <tr class="border-b border-white/10 bg-white/5 text-gray-300 text-xs uppercase font-semibold tracking-wider">
              <th class="px-6 py-4">Staf &amp; Departemen</th>
              <th class="px-6 py-4">Rentang &amp; Total</th>
              <th class="px-6 py-4">Rincian Kategori</th>
              <th class="px-6 py-4">Alasan</th>
              <th class="px-6 py-4">Acuan Payroll (Prorata)</th>
              <th class="px-6 py-4 text-center">Status &amp; Review</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/5 text-sm text-gray-300">
            <tr v-if="loading">
              <td colspan="6" class="px-6 py-12 text-center text-gray-400">Memuat data pengajuan cuti...</td>
            </tr>
            <tr v-for="req in data?.leave_requests" :key="req.id" class="hover:bg-white/5 transition-all duration-200">
              <td class="px-6 py-4">
                <div class="font-semibold text-white">{{ req.user_name || 'Staff' }}</div>
                <div class="text-xs text-gray-400">
                  {{ req.department_name || '-' }} • {{ req.position_name || '-' }}
                  <span
                    v-if="req.is_leader"
                    class="ml-1 inline-flex items-center px-1 py-0.2 rounded text-[10px] bg-amber-500/10 text-amber-300 border border-amber-500/20"
                  >
                    👑 Leader
                  </span>
                </div>
              </td>
              <td class="px-6 py-4">
                <div class="font-medium text-white">{{ formatDateId(req.start_date) }} - {{ formatDateId(req.end_date) }}</div>
                <div class="text-xs text-emerald-400 font-semibold mt-0.5">Total: {{ req.total_days }} Hari</div>
              </td>
              <td class="px-6 py-4">
                <div class="flex flex-wrap gap-1 max-w-xs">
                  <span
                    v-for="item in req.items"
                    :key="item.id"
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded text-[11px] border"
                    :class="adminLeaveCategoryStyle(item.category)"
                    :title="item.note || ''"
                  >
                    <span>{{ item.category }}: {{ item.days_count }}h</span>
                    <span v-if="item.note" class="text-[10px] opacity-75 italic font-normal">• {{ truncateText(item.note, 15) }}</span>
                    <button
                      v-if="item.category === 'Tukar PH'"
                      type="button"
                      class="ml-1 px-1.5 py-0.2 rounded bg-indigo-500/25 text-indigo-300 hover:bg-indigo-500/40 text-[10px] font-bold transition cursor-pointer"
                      title="Verifikasi kehadiran fisik staf pada tanggal yang diklaim"
                      @click="openVerifyModal(req, item)"
                    >
                      🔍 Cek
                    </button>
                  </span>
                </div>
              </td>
              <td class="px-6 py-4">
                <div class="text-xs text-gray-300 max-w-xs truncate" :title="req.reason">{{ req.reason }}</div>
                <div v-if="req.medical_certificate_url" class="mt-1">
                  <button
                    type="button"
                    class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[10px] font-semibold text-amber-300 bg-amber-500/15 hover:bg-amber-500/25 border border-amber-500/30 transition shadow-sm cursor-pointer"
                    @click="openMedicalCertificate(req)"
                  >
                    <span>📎</span> Surat Dokter
                  </button>
                </div>
                <div v-if="req.created_at_label" class="text-[10px] text-gray-500 mt-0.5">
                  Diajukan: {{ req.created_at_label }}
                </div>
              </td>
              <td class="px-6 py-4">
                <template v-if="req.leave_duty_days > 0">
                  <div class="inline-flex items-center gap-1.5 px-2.5 py-1 rounded-lg text-xs font-semibold bg-cyan-500/10 text-cyan-300 border border-cyan-500/20">
                    <span>ℹ️</span>
                    <span>Izin Tugas / Prorata ({{ req.leave_duty_days }} Hari)</span>
                  </div>
                  <div class="text-[10px] text-gray-500 mt-0.5">Rujukan penyesuaian payroll</div>
                </template>
                <span v-else class="text-xs text-gray-500">-</span>
              </td>
              <td class="px-6 py-4 text-center">
                <template v-if="req.status === 'approved'">
                  <span class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                    ✓ Disetujui
                  </span>
                  <div class="text-[10px] text-gray-400 mt-1">{{ req.approver_name || 'Sistem' }}</div>
                  <div v-if="req.pdf_payload" class="mt-2">
                    <button
                      type="button"
                      class="inline-flex items-center gap-1 px-2.5 py-1 rounded-lg text-[11px] font-semibold text-sky-300 bg-sky-500/15 hover:bg-sky-500/25 border border-sky-500/30 transition cursor-pointer"
                      @click="openLeavePdfPreview(req.pdf_payload)"
                    >
                      <svg class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                        <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 17h2a2 2 0 002-2v-4a2 2 0 00-2-2H5a2 2 0 00-2 2v4a2 2 0 002 2h2m2 4h6a2 2 0 002-2v-4a2 2 0 00-2-2H9a2 2 0 00-2 2v4a2 2 0 002 2zm8-12V5a2 2 0 00-2-2H9a2 2 0 00-2 2v4h10z" />
                      </svg>
                      Cetak PDF
                    </button>
                  </div>
                </template>
                <template v-else-if="req.status === 'rejected'">
                  <span class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-rose-500/10 text-rose-400 border border-rose-500/20">
                    ✕ Ditolak
                  </span>
                  <div v-if="req.action_note" class="text-[10px] text-gray-400 mt-1 max-w-37.5 truncate" :title="req.action_note">
                    {{ req.action_note }}
                  </div>
                </template>
                <span v-else-if="req.status === 'cancelled'" class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-gray-500/10 text-gray-400 border border-gray-500/20">
                  Dibatalkan
                </span>
                <span v-else class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-400 border border-amber-500/20">
                  ⏳ Menunggu Review
                </span>
              </td>
            </tr>
            <tr v-if="!loading && !data?.leave_requests?.length">
              <td colspan="6" class="px-6 py-12 text-center text-gray-500">
                Tidak ada data pengajuan cuti yang cocok dengan filter.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="data?.total_pages > 1" class="mt-4 flex items-center justify-between text-xs text-gray-400">
      <span>Halaman {{ data.page }} dari {{ data.total_pages }}</span>
      <div class="flex gap-2">
        <button
          type="button"
          :disabled="data.page <= 1"
          class="px-3 py-1.5 rounded-xl bg-white/5 border border-white/10 text-gray-300 hover:bg-white/10 disabled:opacity-40 cursor-pointer"
          @click="load(data.page - 1)"
        >
          Sebelumnya
        </button>
        <button
          type="button"
          :disabled="data.page >= data.total_pages"
          class="px-3 py-1.5 rounded-xl bg-white/5 border border-white/10 text-gray-300 hover:bg-white/10 disabled:opacity-40 cursor-pointer"
          @click="load(data.page + 1)"
        >
          Berikutnya
        </button>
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
      endpoint="/admin/leaves/verify-attendance"
      @close="verifyModal.open = false"
    />
  </AdminLayout>
</template>
