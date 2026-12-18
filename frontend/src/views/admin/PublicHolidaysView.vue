<script setup>
import { computed, onMounted, ref } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const data = ref(null)
const year = ref(new Date().getFullYear())
const religion = ref('')
const search = ref('')
const page = ref(1)
const loading = ref(true)
const error = ref('')
const success = ref('')

const modal = ref({ open: false, id: null, name: '', holiday_date: '', religion: '', description: '' })
const bulkModal = ref({
  open: false,
  file: null,
  skip_duplicates: true,
  pasteOpen: false,
  pasteText: '',
  replaceEmpty: true,
  rows: [],
})

const hasFilters = computed(() => !!(search.value || religion.value))

function formatLongDate(dateStr) {
  if (!dateStr) return '-'
  const d = new Date(`${dateStr.slice(0, 10)}T00:00:00`)
  if (Number.isNaN(d.getTime())) return dateStr
  return new Intl.DateTimeFormat('id-ID', { day: '2-digit', month: 'long', year: 'numeric' }).format(d)
}

function formatWeekday(dateStr) {
  if (!dateStr) return ''
  const d = new Date(`${dateStr.slice(0, 10)}T00:00:00`)
  if (Number.isNaN(d.getTime())) return ''
  return new Intl.DateTimeFormat('id-ID', { weekday: 'long' }).format(d)
}

async function load(p = page.value) {
  error.value = ''
  try {
    const res = await apiRequest(
      `/admin/public-holidays?year=${year.value}&religion=${encodeURIComponent(religion.value)}&search=${encodeURIComponent(search.value)}&page=${p}`,
      { token: auth.token },
    )
    data.value = res.data
    page.value = res.data.page
    year.value = res.data.year
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

function resetFilters() {
  religion.value = ''
  search.value = ''
  load(1)
}

function openForm(item = null) {
  modal.value = {
    open: true,
    id: item?.id || null,
    name: item?.name || '',
    holiday_date: item?.holiday_date || `${year.value}-01-01`,
    religion: item?.religion || '',
    description: item?.description || '',
  }
}

async function save() {
  error.value = ''
  success.value = ''
  try {
    const url = modal.value.id ? `/admin/public-holidays/${modal.value.id}` : '/admin/public-holidays'
    const method = modal.value.id ? 'PUT' : 'POST'
    const res = await apiRequest(url, {
      method,
      token: auth.token,
      body: {
        name: modal.value.name,
        holiday_date: modal.value.holiday_date,
        religion: modal.value.religion || null,
        description: modal.value.description || null,
      },
    })
    modal.value.open = false
    success.value = res.message
    await load(page.value)
  } catch (err) {
    error.value = err.message
  }
}

async function remove(item) {
  if (!window.confirm(`Hapus hari libur ${item.name}?`)) return
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest(`/admin/public-holidays/${item.id}`, { method: 'DELETE', token: auth.token })
    success.value = res.message
    await load(page.value)
  } catch (err) {
    error.value = err.message
  }
}

function emptyRow() {
  return { holiday_date: '', name: '', religion: '', description: '' }
}

function openBulkModal() {
  bulkModal.value = {
    open: true,
    file: null,
    skip_duplicates: true,
    pasteOpen: false,
    pasteText: '',
    replaceEmpty: true,
    rows: Array.from({ length: 5 }, emptyRow),
  }
}

function addBulkRows(count) {
  for (let i = 0; i < count; i++) bulkModal.value.rows.push(emptyRow())
}

function clearEmptyBulkRows() {
  const kept = bulkModal.value.rows.filter((r) => r.holiday_date || r.name || r.religion || r.description)
  bulkModal.value.rows = kept.length ? kept : [emptyRow()]
}

function applyPaste() {
  const lines = bulkModal.value.pasteText
    .split(/\r?\n/)
    .map((l) => l.trim())
    .filter(Boolean)
  if (!lines.length) return

  const parsed = lines.map((line) => {
    const delim = line.includes('\t') ? '\t' : line.includes(';') ? ';' : ','
    const parts = line.split(delim).map((p) => p.trim())
    return {
      holiday_date: parts[0] || '',
      name: parts[1] || '',
      religion: parts[2] || '',
      description: parts[3] || '',
    }
  })

  if (bulkModal.value.replaceEmpty) {
    bulkModal.value.rows = bulkModal.value.rows.filter((r) => r.holiday_date || r.name)
  }
  bulkModal.value.rows.push(...parsed)
  bulkModal.value.pasteText = ''
  bulkModal.value.pasteOpen = false
}

async function downloadTemplate() {
  const base = import.meta.env.VITE_API_BASE_URL || '/api/v1'
  const resp = await fetch(`${base}/admin/public-holidays/bulk-template`, {
    headers: { Authorization: `Bearer ${auth.token}` },
  })
  const blob = await resp.blob()
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = 'template-hari-libur.xlsx'
  a.click()
  URL.revokeObjectURL(url)
}

async function submitImportFile() {
  if (!bulkModal.value.file) return
  error.value = ''
  success.value = ''
  try {
    const fd = new FormData()
    fd.append('file', bulkModal.value.file)
    fd.append('skip_duplicates', bulkModal.value.skip_duplicates ? '1' : '0')
    const res = await apiRequest('/admin/public-holidays/bulk-import', {
      method: 'POST',
      token: auth.token,
      body: fd,
    })
    bulkModal.value.open = false
    success.value = res.message
    await load(1)
  } catch (err) {
    error.value = err.message
  }
}

async function submitBulkRows() {
  error.value = ''
  success.value = ''
  try {
    const holidays = bulkModal.value.rows.filter((r) => r.holiday_date || r.name)
    const res = await apiRequest('/admin/public-holidays/bulk', {
      method: 'POST',
      token: auth.token,
      body: {
        holidays,
        skip_duplicates: bulkModal.value.skip_duplicates,
      },
    })
    bulkModal.value.open = false
    success.value = res.message
    await load(1)
  } catch (err) {
    error.value = err.message
  }
}

onMounted(() => load(1))
</script>

<template>
  <AdminLayout>
    <!-- Header Section -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
      <div>
        <h1 class="text-2xl sm:text-3xl font-bold text-white mb-2">
          Hari Libur Nasional &amp; PH 📅
        </h1>
        <p class="text-gray-400 text-sm sm:text-base">
          Daftar hari libur resmi (Public Holiday) sebagai referensi acuan persetujuan cuti &amp; tukar off bagi atasan.
        </p>
      </div>
      <div class="flex flex-wrap items-center gap-2.5">
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-sky-500/15 border border-sky-500/30 text-sky-400 font-semibold text-sm hover:bg-blue-500 hover:text-white transition duration-300 cursor-pointer"
          @click="openBulkModal"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 16v1a3 3 0 003 3h10a3 3 0 003-3v-1m-4-8l-4-4m0 0L8 8m4-4v12" />
          </svg>
          Bulk Insert / Import
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:shadow-emerald-500/40 hover:from-emerald-400 hover:to-teal-500 transition duration-300 cursor-pointer"
          @click="openForm()"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          Tambah Hari Libur
        </button>
      </div>
    </div>

    <div v-if="success" class="mb-6 p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-sm">
      {{ success }}
    </div>
    <div v-if="error" class="mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm">
      {{ error }}
    </div>

    <!-- Filter & Search Bar -->
    <div class="flex flex-col sm:flex-row items-stretch sm:items-center justify-between gap-4 mb-6">
      <form class="flex flex-wrap items-center gap-2" @submit.prevent="load(1)">
        <select
          v-model="year"
          class="px-4 py-2.5 rounded-xl bg-slate-900/50 border border-white/10 text-white text-sm focus:outline-none focus:border-emerald-500"
          @change="load(1)"
        >
          <option v-for="y in data?.available_years" :key="y" :value="y">Tahun {{ y }}</option>
        </select>

        <select
          v-model="religion"
          class="px-4 py-2.5 rounded-xl bg-slate-900/50 border border-white/10 text-white text-sm focus:outline-none focus:border-emerald-500"
          @change="load(1)"
        >
          <option value="">Semua Agama / Cakupan</option>
          <option value="__none__">Umum / Nasional</option>
          <option v-for="r in data?.available_religions" :key="r" :value="r">{{ r }}</option>
        </select>

        <input
          v-model="search"
          type="text"
          placeholder="Cari nama hari libur..."
          class="px-4 py-2.5 rounded-xl bg-white/5 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm transition"
        />
        <button type="submit" class="px-4 py-2.5 rounded-xl bg-white/10 border border-white/10 text-white hover:bg-white/20 transition text-sm font-semibold cursor-pointer">
          Cari
        </button>
        <button
          v-if="hasFilters"
          type="button"
          class="px-4 py-2.5 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:bg-rose-500 hover:text-white transition text-sm font-semibold cursor-pointer"
          @click="resetFilters"
        >
          Reset
        </button>
      </form>
    </div>

    <!-- Table Card -->
    <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl overflow-hidden shadow-xl mb-6">
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse whitespace-nowrap">
          <thead>
            <tr class="border-b border-white/10 bg-white/5 text-gray-300 text-xs uppercase font-semibold tracking-wider">
              <th class="px-6 py-4">Tanggal Libur</th>
              <th class="px-6 py-4">Nama Hari Libur</th>
              <th class="px-6 py-4">Agama</th>
              <th class="px-6 py-4">Keterangan</th>
              <th class="px-6 py-4 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/5 text-sm text-gray-300">
            <tr v-if="loading">
              <td colspan="5" class="px-6 py-12 text-center text-gray-500">Memuat hari libur...</td>
            </tr>
            <tr v-for="h in data?.holidays" :key="h.id" class="hover:bg-white/5 transition-all duration-200">
              <td class="px-6 py-4">
                <div class="font-semibold text-white">{{ formatLongDate(h.holiday_date) }}</div>
                <div class="text-xs text-gray-400">{{ formatWeekday(h.holiday_date) }}</div>
              </td>
              <td class="px-6 py-4">
                <span class="text-white font-medium">{{ h.name }}</span>
              </td>
              <td class="px-6 py-4">
                <span
                  v-if="h.religion"
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-semibold bg-sky-500/15 border border-sky-500/30 text-sky-400"
                >
                  {{ h.religion }}
                </span>
                <span
                  v-else
                  class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-white/5 border border-white/10 text-gray-400"
                >
                  Umum / Nasional
                </span>
              </td>
              <td class="px-6 py-4">
                <span class="text-gray-400 text-xs">{{ h.description || '-' }}</span>
              </td>
              <td class="px-6 py-4 text-right">
                <div class="flex items-center justify-end gap-2">
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-white/5 border border-white/10 text-gray-400 hover:text-white hover:bg-white/10 transition duration-200 cursor-pointer"
                    title="Edit"
                    @click="openForm(h)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:text-white hover:bg-rose-500 transition duration-200 cursor-pointer"
                    title="Hapus"
                    @click="remove(h)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="!loading && !data?.holidays?.length">
              <td colspan="5" class="px-6 py-12 text-center text-gray-500">
                Belum ada hari libur di tahun {{ year }}.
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

    <!-- Single Add/Edit Modal -->
    <div v-if="modal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="w-full max-w-md bg-slate-900 border border-white/10 rounded-2xl p-6 sm:p-8 shadow-2xl">
        <h3 class="text-xl font-bold text-white mb-1">
          {{ modal.id ? 'Edit Hari Libur 📅' : 'Tambah Hari Libur 📅' }}
        </h3>
        <p class="text-xs text-gray-400 mb-6">Tambahkan atau perbarui data hari libur resmi (Public Holiday).</p>

        <form class="space-y-4" @submit.prevent="save">
          <div>
            <label class="block text-sm font-semibold text-gray-300 mb-2">Tanggal Libur</label>
            <input
              v-model="modal.holiday_date"
              type="date"
              required
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm scheme-dark"
            />
          </div>
          <div>
            <label class="block text-sm font-semibold text-gray-300 mb-2">Nama Hari Libur</label>
            <input
              v-model="modal.name"
              type="text"
              required
              placeholder="Misal: Hari Suci Nyepi..."
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm"
            />
          </div>
          <div>
            <label class="block text-sm font-semibold text-gray-300 mb-2">Agama (Opsional)</label>
            <select
              v-model="modal.religion"
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm"
            >
              <option value="">Umum / Nasional</option>
              <option v-for="r in data?.available_religions" :key="r" :value="r">{{ r }}</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-semibold text-gray-300 mb-2">Keterangan</label>
            <textarea
              v-model="modal.description"
              rows="2"
              placeholder="Opsional..."
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm"
            ></textarea>
          </div>
          <div class="flex items-center gap-3 pt-2">
            <button
              type="submit"
              class="px-5 py-3 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:from-emerald-400 hover:to-teal-500 transition duration-300 cursor-pointer"
            >
              Simpan Hari Libur
            </button>
            <button
              type="button"
              class="px-5 py-3 rounded-xl bg-white/5 border border-white/10 text-gray-300 font-semibold text-sm hover:bg-white/10 hover:text-white transition duration-300 cursor-pointer"
              @click="modal.open = false"
            >
              Batal
            </button>
          </div>
        </form>
      </div>
    </div>

    <!-- Bulk Insert / Import Modal -->
    <div v-if="bulkModal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="w-full max-w-5xl max-h-[90vh] overflow-y-auto bg-slate-900 border border-white/10 rounded-2xl p-6 sm:p-8 shadow-2xl space-y-6">
        <div class="flex items-start justify-between gap-4">
          <div>
            <h3 class="text-2xl font-bold text-white mb-1">Bulk Insert Hari Libur 📅</h3>
            <p class="text-xs text-gray-400">
              Tambahkan puluhan data hari libur sekaligus lewat upload Excel/CSV atau tempel langsung dari spreadsheet.
            </p>
          </div>
          <button
            type="button"
            class="px-3 py-1.5 rounded-xl bg-white/5 border border-white/10 text-gray-300 text-xs font-semibold hover:bg-white/10 cursor-pointer"
            @click="bulkModal.open = false"
          >
            ✕ Tutup
          </button>
        </div>

        <!-- Cara 1: Upload Excel / CSV -->
        <div class="bg-white/5 border border-white/10 rounded-2xl p-5">
          <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 mb-4 border-b border-white/10">
            <div>
              <h4 class="text-base font-bold text-white flex items-center gap-2">
                <span class="px-2 py-0.5 rounded-lg bg-emerald-500/15 border border-emerald-500/30 text-emerald-400 text-xs">Cara 1</span>
                Import File Excel / CSV (.xlsx, .xls, .csv)
              </h4>
              <p class="text-xs text-gray-400 mt-1">Cocok untuk mengunggah langsung 75+ data sekaligus dari file spreadsheet.</p>
            </div>
            <button
              type="button"
              class="inline-flex items-center gap-2 px-4 py-2 rounded-xl bg-sky-500/15 border border-sky-500/30 text-sky-400 font-semibold text-xs hover:bg-blue-500 hover:text-white transition shrink-0 cursor-pointer"
              @click="downloadTemplate"
            >
              Download Template (.xlsx)
            </button>
          </div>

          <form class="space-y-4" @submit.prevent="submitImportFile">
            <div class="flex flex-col sm:flex-row sm:items-end gap-4">
              <div class="flex-1 w-full">
                <label class="block text-xs font-semibold text-gray-300 mb-2">Pilih File Excel / CSV</label>
                <input
                  type="file"
                  accept=".xlsx,.xls,.csv"
                  required
                  class="w-full px-3.5 py-2.5 rounded-xl bg-slate-900/50 border border-white/10 text-gray-200 text-sm"
                  @change="(e) => (bulkModal.file = e.target.files?.[0] || null)"
                />
              </div>
              <button
                type="submit"
                class="px-5 py-2.5 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:from-emerald-400 hover:to-teal-500 transition cursor-pointer"
              >
                Upload &amp; Import File
              </button>
            </div>
          </form>
        </div>

        <!-- Cara 2: Multi-Row Table + Paste -->
        <div class="bg-white/5 border border-white/10 rounded-2xl p-5">
          <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 pb-4 mb-4 border-b border-white/10">
            <div>
              <h4 class="text-base font-bold text-white flex items-center gap-2">
                <span class="px-2 py-0.5 rounded-lg bg-purple-500/15 border border-purple-500/30 text-purple-400 text-xs">Cara 2</span>
                Input Massal / Paste dari Excel &amp; Google Sheets
              </h4>
              <p class="text-xs text-gray-400 mt-1">Salin langsung baris data dari Excel lalu klik Paste dari Excel, atau tambahkan baris manual.</p>
            </div>
            <div class="flex flex-wrap items-center gap-2">
              <button
                type="button"
                class="px-3.5 py-2 rounded-xl bg-amber-500/15 border border-amber-500/30 text-amber-300 font-semibold text-xs hover:bg-amber-500 hover:text-white transition cursor-pointer"
                @click="bulkModal.pasteOpen = !bulkModal.pasteOpen"
              >
                Paste dari Excel / Sheets
              </button>
              <button type="button" class="px-3.5 py-2 rounded-xl bg-white/10 border border-white/10 text-white font-semibold text-xs hover:bg-white/20 cursor-pointer" @click="addBulkRows(1)">
                + 1 Baris
              </button>
              <button type="button" class="px-3.5 py-2 rounded-xl bg-white/10 border border-white/10 text-white font-semibold text-xs hover:bg-white/20 cursor-pointer" @click="addBulkRows(10)">
                + 10 Baris
              </button>
              <button type="button" class="px-3.5 py-2 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 font-semibold text-xs hover:bg-rose-500 hover:text-white cursor-pointer" @click="clearEmptyBulkRows">
                Bersihkan Kosong
              </button>
            </div>
          </div>

          <div v-if="bulkModal.pasteOpen" class="mb-5 p-4 rounded-xl bg-slate-950/80 border border-amber-500/30">
            <div class="text-xs text-gray-300 mb-2">
              Tempel (Ctrl+V) data dari Excel / Google Sheets (format: Tanggal [Tab] Nama Hari Libur [Tab] Agama [Tab] Keterangan).
            </div>
            <textarea
              v-model="bulkModal.pasteText"
              rows="5"
              placeholder="2026-03-19&#9;Hari Suci Nyepi&#9;Hindu&#9;Hari Raya Umat Hindu"
              class="w-full px-3.5 py-2.5 rounded-xl bg-slate-900 border border-white/10 text-white text-xs font-mono mb-3"
            ></textarea>
            <div class="flex flex-wrap items-center justify-between gap-3">
              <label class="inline-flex items-center gap-2 text-xs text-gray-300 cursor-pointer">
                <input v-model="bulkModal.replaceEmpty" type="checkbox" class="rounded bg-slate-900 border-white/20 text-emerald-500" />
                <span>Hapus baris kosong yang ada sebelum memasukkan hasil paste</span>
              </label>
              <div class="flex items-center gap-2">
                <button type="button" class="px-4 py-2 rounded-xl bg-emerald-500/15 border border-emerald-500/30 text-emerald-400 font-semibold text-xs hover:bg-emerald-500 hover:text-white cursor-pointer" @click="applyPaste">
                  Masukkan ke Tabel
                </button>
                <button type="button" class="px-3.5 py-2 rounded-xl bg-white/5 border border-white/10 text-gray-300 font-semibold text-xs cursor-pointer" @click="bulkModal.pasteOpen = false">
                  Tutup
                </button>
              </div>
            </div>
          </div>

          <form @submit.prevent="submitBulkRows">
            <div class="overflow-x-auto rounded-xl border border-white/10 mb-4">
              <table class="w-full text-left border-collapse">
                <thead>
                  <tr class="border-b border-white/10 bg-white/5 text-gray-300 text-xs uppercase font-semibold">
                    <th class="px-3 py-3 w-10 text-center">#</th>
                    <th class="px-3 py-3">Tanggal *</th>
                    <th class="px-3 py-3">Nama Hari Libur *</th>
                    <th class="px-3 py-3">Agama</th>
                    <th class="px-3 py-3">Keterangan</th>
                    <th class="px-3 py-3 w-14 text-center">Hapus</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-white/5 text-xs">
                  <tr v-for="(row, idx) in bulkModal.rows" :key="idx" class="hover:bg-white/5">
                    <td class="px-3 py-2 text-center text-gray-400">{{ idx + 1 }}</td>
                    <td class="px-3 py-2">
                      <input v-model="row.holiday_date" type="date" class="w-full px-2.5 py-2 rounded-lg bg-slate-900/60 border border-white/10 text-white scheme-dark" />
                    </td>
                    <td class="px-3 py-2">
                      <input v-model="row.name" type="text" placeholder="Nama hari libur..." class="w-full px-2.5 py-2 rounded-lg bg-slate-900/60 border border-white/10 text-white" />
                    </td>
                    <td class="px-3 py-2">
                      <select v-model="row.religion" class="w-full px-2.5 py-2 rounded-lg bg-slate-900/60 border border-white/10 text-white">
                        <option value="">-- Umum --</option>
                        <option v-for="r in data?.available_religions" :key="r" :value="r">{{ r }}</option>
                      </select>
                    </td>
                    <td class="px-3 py-2">
                      <input v-model="row.description" type="text" placeholder="Opsional..." class="w-full px-2.5 py-2 rounded-lg bg-slate-900/60 border border-white/10 text-white" />
                    </td>
                    <td class="px-3 py-2 text-center">
                      <button
                        type="button"
                        class="p-1.5 rounded-lg bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:bg-rose-500 hover:text-white cursor-pointer"
                        @click="bulkModal.rows.splice(idx, 1)"
                      >
                        ✕
                      </button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>

            <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
              <label class="inline-flex items-center gap-2 text-xs text-gray-300 cursor-pointer">
                <input v-model="bulkModal.skip_duplicates" type="checkbox" class="rounded bg-slate-900 border-white/20 text-emerald-500" />
                <span>Lewati baris identik (tanggal, nama &amp; agama sama sudah terdaftar)</span>
              </label>
              <button
                type="submit"
                class="px-5 py-2.5 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:from-emerald-400 hover:to-teal-500 transition cursor-pointer"
              >
                Simpan Semua Baris
              </button>
            </div>
          </form>
        </div>
      </div>
    </div>
  </AdminLayout>
</template>
