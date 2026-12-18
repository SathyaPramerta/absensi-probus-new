<script setup>
import { onMounted, ref } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const schedules = ref([])
const loading = ref(true)
const error = ref('')
const success = ref('')

const dayNames = [
  { day_of_week: 1, label: 'Senin' },
  { day_of_week: 2, label: 'Selasa' },
  { day_of_week: 3, label: 'Rabu' },
  { day_of_week: 4, label: 'Kamis' },
  { day_of_week: 5, label: 'Jumat' },
  { day_of_week: 6, label: 'Sabtu' },
  { day_of_week: 0, label: 'Minggu' },
]

const modal = ref({ open: false, id: null, name: '', days: [] })

async function load() {
  error.value = ''
  try {
    const res = await apiRequest('/admin/work-schedules', { token: auth.token })
    schedules.value = res.data || []
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

function openForm(item = null) {
  const days = dayNames.map((d) => {
    const found = item?.days?.find((x) => x.day_of_week === d.day_of_week)
    return {
      day_of_week: d.day_of_week,
      label: d.label,
      is_workday: found ? Boolean(found.is_workday) : d.day_of_week !== 0,
      check_in_time: found?.check_in_time ? found.check_in_time.slice(0, 5) : '09:00',
      check_out_time: found?.check_out_time ? found.check_out_time.slice(0, 5) : '17:00',
    }
  })
  modal.value = { open: true, id: item?.id || null, name: item?.name || '', days }
}

async function save() {
  error.value = ''
  success.value = ''
  try {
    const url = modal.value.id ? `/admin/work-schedules/${modal.value.id}` : '/admin/work-schedules'
    const method = modal.value.id ? 'PUT' : 'POST'
    const res = await apiRequest(url, {
      method,
      token: auth.token,
      body: { name: modal.value.name, days: modal.value.days },
    })
    modal.value.open = false
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

async function remove(item) {
  if (!window.confirm('Apakah Anda yakin ingin menghapus jadwal kerja ini? Semua relasi detail jadwal hari kerja akan ikut terhapus.')) return
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest(`/admin/work-schedules/${item.id}`, { method: 'DELETE', token: auth.token })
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
          Jadwal Kerja 📅
        </h1>
        <p class="text-gray-400 text-sm sm:text-base">Kelola daftar jenis jadwal kerja staff di perusahaan Anda.</p>
      </div>
      <div>
        <button
          type="button"
          class="inline-flex items-center gap-2 px-4 py-2.5 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:shadow-emerald-500/40 hover:from-emerald-400 hover:to-teal-500 transition duration-300 cursor-pointer"
          @click="openForm()"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4" />
          </svg>
          Tambah Jadwal
        </button>
      </div>
    </div>

    <div v-if="success" class="mb-6 p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-sm">
      {{ success }}
    </div>
    <div v-if="error" class="mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm">
      {{ error }}
    </div>

    <!-- Table Card -->
    <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl overflow-hidden shadow-xl">
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse">
          <thead>
            <tr class="border-b border-white/10 bg-white/5 text-gray-300 text-xs uppercase font-semibold tracking-wider">
              <th class="px-6 py-4 w-20">ID</th>
              <th class="px-6 py-4">Nama Jadwal</th>
              <th class="px-6 py-4 w-48 text-center">Konfigurasi Hari</th>
              <th class="px-6 py-4 w-44 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/5 text-sm text-gray-300">
            <tr v-if="loading">
              <td colspan="4" class="px-6 py-12 text-center text-gray-500">Memuat jadwal kerja...</td>
            </tr>
            <tr v-for="ws in schedules" :key="ws.id" class="hover:bg-white/5 transition-all duration-200">
              <td class="px-6 py-4 font-mono text-gray-500">#{{ ws.id }}</td>
              <td class="px-6 py-4">
                <div class="font-semibold text-white">{{ ws.name }}</div>
                <div class="mt-1 flex flex-wrap gap-1.5 text-[11px] text-gray-400">
                  <span v-for="d in ws.days" :key="d.id" class="px-1.5 py-0.5 rounded bg-white/5 border border-white/5">
                    {{ dayNames.find((x) => x.day_of_week === d.day_of_week)?.label?.slice(0, 3) }}:
                    <span v-if="d.is_workday" class="text-emerald-400">{{ d.check_in_time.slice(0, 5) }}-{{ d.check_out_time.slice(0, 5) }}</span>
                    <span v-else class="text-amber-400">Libur</span>
                  </span>
                </div>
              </td>
              <td class="px-6 py-4 text-center">
                <span class="inline-flex items-center px-2.5 py-1.5 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                  {{ ws.days?.length || 0 }} Hari Terdaftar
                </span>
              </td>
              <td class="px-6 py-4 text-right">
                <div class="flex items-center justify-end gap-2">
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-white/5 border border-white/10 text-gray-400 hover:text-white hover:bg-white/10 transition duration-200 cursor-pointer"
                    title="Edit"
                    @click="openForm(ws)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:text-white hover:bg-rose-500 transition duration-200 cursor-pointer"
                    title="Hapus"
                    @click="remove(ws)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="!loading && schedules.length === 0">
              <td colspan="4" class="px-6 py-12 text-center text-gray-500">
                Tidak ada data jadwal kerja.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="modal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="w-full max-w-4xl max-h-[90vh] overflow-y-auto bg-slate-900 border border-white/10 rounded-2xl p-6 sm:p-8 shadow-2xl">
        <h3 class="text-2xl font-bold text-white mb-1">
          {{ modal.id ? 'Edit Jadwal Kerja 📅' : 'Tambah Jadwal Kerja 📅' }}
        </h3>
        <p class="text-xs text-gray-400 mb-6">
          Buat atau perbarui jadwal kerja reguler beserta konfigurasi jam kerjanya.
        </p>

        <form @submit.prevent="save">
          <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
            <!-- Left Info -->
            <div class="lg:col-span-1">
              <div class="bg-white/5 border border-white/10 rounded-2xl p-5">
                <h4 class="text-base font-bold text-white mb-4 flex items-center gap-2">
                  <span>ℹ️</span> Informasi Utama
                </h4>
                <div class="mb-4">
                  <label class="block text-sm font-semibold text-gray-300 mb-2">Nama Jadwal Kerja</label>
                  <input
                    v-model="modal.name"
                    type="text"
                    required
                    placeholder="Misal: Shift Pagi, Jam Kantor Standar..."
                    class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm"
                  />
                </div>
                <div class="flex flex-col gap-3 mt-6">
                  <button
                    type="submit"
                    class="w-full py-3 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:from-emerald-400 hover:to-teal-500 transition duration-300 cursor-pointer"
                  >
                    Simpan Jadwal
                  </button>
                  <button
                    type="button"
                    class="w-full py-3 rounded-xl bg-white/5 border border-white/10 text-gray-300 font-semibold text-sm hover:bg-white/10 hover:text-white transition duration-300 cursor-pointer"
                    @click="modal.open = false"
                  >
                    Batal
                  </button>
                </div>
              </div>
            </div>

            <!-- Right Daily Config -->
            <div class="lg:col-span-2">
              <div class="bg-white/5 border border-white/10 rounded-2xl p-5">
                <h4 class="text-base font-bold text-white mb-4 flex items-center gap-2">
                  <span>⚙️</span> Konfigurasi Waktu Harian
                </h4>
                <div class="space-y-3">
                  <div
                    v-for="d in modal.days"
                    :key="d.day_of_week"
                    class="p-4 rounded-xl border border-white/5 bg-slate-900/30 flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4"
                  >
                    <div class="flex items-center gap-3">
                      <input
                        v-model="d.is_workday"
                        type="checkbox"
                        class="w-5 h-5 rounded border-white/10 text-emerald-500 bg-slate-900/50 focus:ring-emerald-500/20 cursor-pointer"
                      />
                      <span class="font-semibold text-white text-base min-w-[80px]">{{ d.label }}</span>
                    </div>

                    <div class="flex items-center gap-3 justify-end">
                      <div class="flex flex-col gap-1">
                        <span class="text-[10px] text-gray-500 uppercase font-semibold">Jam Masuk</span>
                        <input
                          v-model="d.check_in_time"
                          type="time"
                          :disabled="!d.is_workday"
                          :class="[
                            'px-3 py-2 rounded-lg bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm scheme-dark',
                            !d.is_workday ? 'opacity-30 pointer-events-none' : '',
                          ]"
                        />
                      </div>
                      <span class="text-gray-600 mt-5">-</span>
                      <div class="flex flex-col gap-1">
                        <span class="text-[10px] text-gray-500 uppercase font-semibold">Jam Pulang</span>
                        <input
                          v-model="d.check_out_time"
                          type="time"
                          :disabled="!d.is_workday"
                          :class="[
                            'px-3 py-2 rounded-lg bg-slate-900/50 border border-white/10 text-white focus:outline-none focus:border-emerald-500 text-sm scheme-dark',
                            !d.is_workday ? 'opacity-30 pointer-events-none' : '',
                          ]"
                        />
                      </div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </form>
      </div>
    </div>
  </AdminLayout>
</template>
