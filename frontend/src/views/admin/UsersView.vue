<script setup>
import { onMounted, ref } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const data = ref(null)
const search = ref('')
const page = ref(1)
const loading = ref(true)
const error = ref('')
const success = ref('')
const modal = ref({ open: false, id: null, form: {} })

function formatDateDMY(dateStr) {
  if (!dateStr) return '-'
  const parts = dateStr.slice(0, 10).split('-')
  if (parts.length !== 3) return dateStr
  return `${parts[2]}/${parts[1]}/${parts[0]}`
}

async function load(p = page.value) {
  error.value = ''
  try {
    const res = await apiRequest(`/admin/users?page=${p}&search=${encodeURIComponent(search.value)}`, {
      token: auth.token,
    })
    data.value = res.data
    page.value = res.data.page
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

function resetSearch() {
  search.value = ''
  load(1)
}

function openForm(u = null) {
  modal.value = {
    open: true,
    id: u?.id || null,
    form: {
      name: u?.name || '',
      email: u?.email || '',
      religion: u?.religion || '',
      department_id: u?.department_id || data.value?.departments?.[0]?.id || '',
      position_id: u?.position_id || data.value?.positions?.[0]?.id || '',
      work_schedule_id: u?.work_schedule_id || '',
      join_date: u?.join_date || new Date().toISOString().slice(0, 10),
      official_date: u?.official_date || '',
      leave_quota_override: u?.leave_quota_override ?? '',
      leave_quota_override_year: u?.leave_quota_override_year ?? '',
      is_active: u ? Boolean(u.is_active) : true,
    },
  }
}

async function save() {
  error.value = ''
  success.value = ''
  try {
    const f = modal.value.form
    const payload = {
      name: f.name,
      email: f.email,
      religion: f.religion || null,
      department_id: Number(f.department_id),
      position_id: Number(f.position_id),
      work_schedule_id: f.work_schedule_id ? Number(f.work_schedule_id) : null,
      join_date: f.join_date,
      official_date: f.official_date || null,
      leave_quota_override: f.leave_quota_override !== '' ? Number(f.leave_quota_override) : null,
      leave_quota_override_year: f.leave_quota_override_year !== '' ? Number(f.leave_quota_override_year) : null,
      is_active: Boolean(f.is_active),
    }

    const url = modal.value.id ? `/admin/users/${modal.value.id}` : '/admin/users'
    const method = modal.value.id ? 'PUT' : 'POST'
    const res = await apiRequest(url, { method, token: auth.token, body: payload })
    modal.value.open = false
    success.value = res.message
    await load(page.value)
  } catch (err) {
    error.value = err.message
  }
}

async function resetPin(u) {
  if (!window.confirm('Apakah Anda yakin ingin mereset PIN staff ini menjadi 123456?')) return
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest(`/admin/users/${u.id}/reset-pin`, { method: 'POST', token: auth.token })
    success.value = res.message
  } catch (err) {
    error.value = err.message
  }
}

async function remove(u) {
  if (!window.confirm('Apakah Anda yakin ingin menghapus staff ini?')) return
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest(`/admin/users/${u.id}`, { method: 'DELETE', token: auth.token })
    success.value = res.message
    await load(page.value)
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
          Data staff 👥
        </h1>
        <p class="text-gray-400 text-sm sm:text-base">Kelola akun staff, status aktif, dan reset PIN login.</p>
      </div>
      <div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:shadow-emerald-500/40 hover:from-emerald-400 hover:to-teal-500 transition duration-300 cursor-pointer"
          @click="openForm()"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M18 9v3m0 0v3m0-3h3m-3 0h-3m-2-5a4 4 0 11-8 0 4 4 0 018 0zM3 20a6 6 0 0112 0v1H3v-1z" />
          </svg>
          Tambah staff
        </button>
      </div>
    </div>

    <div v-if="success" class="mb-6 p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-sm">
      {{ success }}
    </div>
    <div v-if="error" class="mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm">
      {{ error }}
    </div>

    <!-- Search Bar -->
    <div class="mb-6 max-w-md">
      <form class="flex items-center gap-2" @submit.prevent="load(1)">
        <input
          v-model="search"
          type="text"
          placeholder="Cari nama atau email..."
          class="w-full px-4 py-2.5 rounded-xl bg-white/5 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm transition"
        />
        <button type="submit" class="px-4 py-2.5 rounded-xl bg-white/10 border border-white/10 text-white hover:bg-white/20 transition text-sm font-semibold cursor-pointer">
          Cari
        </button>
        <button
          v-if="search"
          type="button"
          class="px-4 py-2.5 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:bg-rose-500 hover:text-white transition text-sm font-semibold cursor-pointer"
          @click="resetSearch"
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
              <th class="px-6 py-4">Nama</th>
              <th class="px-6 py-4">Departemen &amp; Jabatan</th>
              <th class="px-6 py-4">Masa Kerja &amp; Cuti</th>
              <th class="px-6 py-4">Jadwal Kerja</th>
              <th class="px-6 py-4 text-center">Status</th>
              <th class="px-6 py-4 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/5 text-sm text-gray-300">
            <tr v-if="loading">
              <td colspan="6" class="px-6 py-12 text-center text-gray-500">Memuat data staff...</td>
            </tr>
            <tr v-for="u in data?.users" :key="u.id" class="hover:bg-white/5 transition-all duration-200">
              <td class="px-6 py-4">
                <div class="font-semibold text-white">{{ u.name }}</div>
                <div class="text-xs text-gray-500">{{ u.email }}</div>
                <span
                  v-if="u.religion"
                  class="inline-flex items-center px-1.5 py-0.5 mt-1 rounded text-[10px] font-semibold bg-sky-500/15 text-sky-400 border border-sky-500/30"
                >
                  {{ u.religion }}
                </span>
              </td>
              <td class="px-6 py-4">
                <div class="text-white">{{ u.department_name || '-' }}</div>
                <div class="text-xs text-gray-400 flex items-center gap-1.5">
                  <span>{{ u.position_name || '-' }}</span>
                  <span
                    v-if="u.is_leader"
                    class="inline-flex items-center px-1.5 py-0.2 rounded text-[10px] font-semibold bg-amber-500/10 text-amber-300 border border-amber-500/20"
                  >
                    👑 Leader
                  </span>
                </div>
              </td>
              <td class="px-6 py-4">
                <div class="text-xs text-gray-300">
                  Masuk: <span class="font-medium text-white">{{ formatDateDMY(u.join_date) }}</span>
                </div>
                <div class="text-xs mt-0.5">
                  <span v-if="u.official_date" class="text-gray-400">Resmi: {{ formatDateDMY(u.official_date) }}</span>
                  <span v-else class="inline-flex items-center px-1.5 py-0.5 rounded text-[10px] font-medium bg-amber-500/10 text-amber-400">
                    Probation
                  </span>
                </div>
                <div v-if="u.leave_quota_override !== null && u.leave_quota_override !== undefined" class="mt-1">
                  <span class="inline-flex items-center px-2 py-0.5 rounded-full text-[11px] font-medium bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                    Override Kuota: {{ u.leave_quota_override }}h ({{ u.leave_quota_override_year || '-' }})
                  </span>
                </div>
              </td>
              <td class="px-6 py-4">
                <span v-if="u.work_schedule_name" class="text-gray-300">{{ u.work_schedule_name }}</span>
                <span v-else class="text-gray-500 italic">Belum Diatur</span>
              </td>
              <td class="px-6 py-4 text-center">
                <span
                  v-if="u.is_active"
                  class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20"
                >
                  Aktif
                </span>
                <span
                  v-else
                  class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-gray-500/10 text-gray-400 border border-gray-500/20"
                >
                  Nonaktif
                </span>
              </td>
              <td class="px-6 py-4 text-right">
                <div class="flex items-center justify-end gap-2">
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-yellow-500/10 border border-yellow-500/20 text-yellow-400 hover:text-white hover:bg-yellow-500 transition duration-200 cursor-pointer"
                    title="Reset PIN ke 123456"
                    @click="resetPin(u)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m-2 4a5 5 0 11-4-4l6-6h3v3l-5 5z" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-white/5 border border-white/10 text-gray-400 hover:text-white hover:bg-white/10 transition duration-200 cursor-pointer"
                    title="Edit Profil"
                    @click="openForm(u)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:text-white hover:bg-rose-500 transition duration-200 cursor-pointer"
                    title="Hapus Akun"
                    @click="remove(u)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="!loading && !data?.users?.length">
              <td colspan="6" class="px-6 py-12 text-center text-gray-500">
                Tidak ada data staff.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Pagination -->
    <div v-if="data?.total_pages > 1" class="mt-4 flex items-center justify-between text-xs text-gray-400">
      <span>Halaman {{ data.page }} dari {{ data.total_pages }} ({{ data.total_rows }} staff)</span>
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

    <!-- Create / Edit Modal -->
    <div v-if="modal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="w-full max-w-2xl max-h-[90vh] overflow-y-auto bg-slate-900 border border-white/10 rounded-2xl p-6 sm:p-8 shadow-2xl">
        <h3 class="text-xl font-bold text-white mb-1">
          {{ modal.id ? 'Edit Data staff 👥' : 'Tambah staff 👥' }}
        </h3>
        <p class="text-xs text-gray-400 mb-6">
          {{ modal.id ? 'Perbarui profil, jadwal kerja, dan status akun staff.' : 'Daftarkan akun staff baru. PIN awal diset otomatis ke 123456.' }}
        </p>

        <form class="space-y-5" @submit.prevent="save">
          <div>
            <label class="block text-sm font-semibold text-gray-300 mb-2">Nama Lengkap</label>
            <input
              v-model="modal.form.name"
              type="text"
              required
              placeholder="Misal: John Doe"
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm"
            />
          </div>

          <div>
            <label class="block text-sm font-semibold text-gray-300 mb-2">Alamat Email</label>
            <input
              v-model="modal.form.email"
              type="email"
              required
              placeholder="Misal: john@company.com"
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm"
            />
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-semibold text-gray-300 mb-2">Agama (Untuk Referensi PH)</label>
              <select
                v-model="modal.form.religion"
                class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm"
              >
                <option value="">-- Pilih Agama (Opsional) --</option>
                <option v-for="r in data?.religions" :key="r" :value="r">{{ r }}</option>
              </select>
            </div>

            <div>
              <label class="block text-sm font-semibold text-gray-300 mb-2">Jadwal Kerja (Opsional)</label>
              <select
                v-model="modal.form.work_schedule_id"
                class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm"
              >
                <option value="">-- Tanpa Jadwal / Diatur Nanti --</option>
                <option v-for="s in data?.schedules" :key="s.id" :value="s.id">{{ s.name }}</option>
              </select>
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-semibold text-gray-300 mb-2">Departemen</label>
              <select
                v-model="modal.form.department_id"
                required
                class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm"
              >
                <option v-for="d in data?.departments" :key="d.id" :value="d.id">{{ d.name }}</option>
              </select>
            </div>

            <div>
              <label class="block text-sm font-semibold text-gray-300 mb-2">Jabatan</label>
              <select
                v-model="modal.form.position_id"
                required
                class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm"
              >
                <option v-for="p in data?.positions" :key="p.id" :value="p.id">{{ p.name }}</option>
              </select>
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-semibold text-gray-300 mb-2">
                Tanggal Masuk (Probation) <span class="text-rose-400">*</span>
              </label>
              <input
                v-model="modal.form.join_date"
                type="date"
                required
                class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm scheme-dark"
              />
              <p class="mt-1.5 text-xs text-gray-500">Awal bergabung / masa probation.</p>
            </div>

            <div>
              <label class="block text-sm font-semibold text-gray-300 mb-2">Tanggal Resmi (Lolos Probation)</label>
              <input
                v-model="modal.form.official_date"
                type="date"
                class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm scheme-dark"
              />
              <p class="mt-1.5 text-xs text-gray-500">Patokan 1 th hak cuti. Kosongkan jika masih probation.</p>
            </div>
          </div>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
            <div>
              <label class="block text-sm font-semibold text-gray-300 mb-2">Override Kuota Cuti (Opsional)</label>
              <input
                v-model="modal.form.leave_quota_override"
                type="number"
                min="0"
                max="50"
                placeholder="Kosongkan = default 12"
                class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm"
              />
            </div>

            <div>
              <label class="block text-sm font-semibold text-gray-300 mb-2">Tahun Override Kuota</label>
              <input
                v-model="modal.form.leave_quota_override_year"
                type="number"
                min="2020"
                max="2100"
                placeholder="Misal: 2026"
                class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm"
              />
            </div>
          </div>

          <div v-if="modal.id" class="pt-1">
            <label class="inline-flex items-center gap-3 cursor-pointer select-none">
              <input
                v-model="modal.form.is_active"
                type="checkbox"
                class="w-4 h-4 rounded border-white/20 bg-slate-900 text-emerald-500 focus:ring-emerald-500"
              />
              <span class="text-sm font-medium text-gray-200">Akun Staff Aktif</span>
            </label>
          </div>

          <div class="flex items-center gap-3 pt-2">
            <button
              type="submit"
              class="px-5 py-3 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:from-emerald-400 hover:to-teal-500 transition duration-300 cursor-pointer"
            >
              Simpan staff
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
  </AdminLayout>
</template>
