<script setup>
import { onMounted, ref } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const items = ref([])
const loading = ref(true)
const error = ref('')
const success = ref('')
const modal = ref({ open: false, id: null, name: '', is_leader: false })

async function load() {
  error.value = ''
  try {
    const res = await apiRequest('/admin/positions', { token: auth.token })
    items.value = res.data || []
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

function openForm(item = null) {
  modal.value = { open: true, id: item?.id || null, name: item?.name || '', is_leader: Boolean(item?.is_leader) }
}

async function save() {
  error.value = ''
  success.value = ''
  try {
    const url = modal.value.id ? `/admin/positions/${modal.value.id}` : '/admin/positions'
    const method = modal.value.id ? 'PUT' : 'POST'
    const res = await apiRequest(url, {
      method,
      token: auth.token,
      body: { name: modal.value.name, is_leader: modal.value.is_leader },
    })
    modal.value.open = false
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

async function remove(item) {
  if (!window.confirm('Apakah Anda yakin ingin menghapus jabatan ini?')) return
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest(`/admin/positions/${item.id}`, { method: 'DELETE', token: auth.token })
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
          Data Jabatan 💼
        </h1>
        <p class="text-gray-400 text-sm sm:text-base">Kelola daftar jabatan/posisi kerja staff di perusahaan Anda.</p>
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
          Tambah Jabatan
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
              <th class="px-6 py-4">Nama Jabatan</th>
              <th class="px-6 py-4 w-44 text-center">Tipe / Peran</th>
              <th class="px-6 py-4 w-44 text-center">Jumlah staff</th>
              <th class="px-6 py-4 w-44 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/5 text-sm text-gray-300">
            <tr v-if="loading">
              <td colspan="5" class="px-6 py-12 text-center text-gray-500">Memuat data jabatan...</td>
            </tr>
            <tr v-for="p in items" :key="p.id" class="hover:bg-white/5 transition-all duration-200">
              <td class="px-6 py-4 font-mono text-gray-500">#{{ p.id }}</td>
              <td class="px-6 py-4 font-semibold text-white">{{ p.name }}</td>
              <td class="px-6 py-4 text-center">
                <span
                  v-if="p.is_leader"
                  class="inline-flex items-center gap-1.5 px-3 py-1 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-400 border border-amber-500/20"
                >
                  <span>👑</span> Leader / Atasan
                </span>
                <span
                  v-else
                  class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-medium bg-slate-500/10 text-slate-400 border border-white/5"
                >
                  Staff Biasa
                </span>
              </td>
              <td class="px-6 py-4 text-center">
                <span
                  :class="[
                    'inline-flex items-center px-2.5 py-1.5 rounded-full text-xs font-semibold border',
                    p.users_count > 0
                      ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'
                      : 'bg-gray-500/10 text-gray-400 border-gray-500/10',
                  ]"
                >
                  {{ p.users_count }} staff
                </span>
              </td>
              <td class="px-6 py-4 text-right">
                <div class="flex items-center justify-end gap-2">
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-white/5 border border-white/10 text-gray-400 hover:text-white hover:bg-white/10 transition duration-200 cursor-pointer"
                    title="Edit"
                    @click="openForm(p)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:text-white hover:bg-rose-500 transition duration-200 cursor-pointer"
                    title="Hapus"
                    @click="remove(p)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="!loading && items.length === 0">
              <td colspan="5" class="px-6 py-12 text-center text-gray-500">
                Tidak ada data jabatan.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="modal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="w-full max-w-xl bg-slate-900 border border-white/10 rounded-2xl p-6 sm:p-8 shadow-2xl">
        <h3 class="text-xl font-bold text-white mb-1">
          {{ modal.id ? 'Edit Jabatan 💼' : 'Tambah Jabatan 💼' }}
        </h3>
        <p class="text-xs text-gray-400 mb-6">
          {{ modal.id ? 'Perbarui informasi jabatan.' : 'Masukkan nama jabatan baru untuk ditambahkan ke sistem.' }}
        </p>

        <form class="space-y-6" @submit.prevent="save">
          <div>
            <label class="block text-sm font-semibold text-gray-300 mb-2">Nama Jabatan</label>
            <input
              v-model="modal.name"
              type="text"
              required
              placeholder="Misal: HR Manager, Software Engineer, Supervisor..."
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition duration-300"
            />
          </div>

          <div class="p-4 rounded-xl bg-slate-900/40 border border-white/5 hover:border-white/10 transition duration-200">
            <label class="flex items-start gap-3 cursor-pointer">
              <input
                v-model="modal.is_leader"
                type="checkbox"
                class="mt-1 w-5 h-5 rounded bg-slate-900 border-white/20 text-emerald-500 focus:ring-emerald-500/20 cursor-pointer"
              />
              <div>
                <span class="block text-sm font-semibold text-white">
                  👑 Tandai sebagai Jabatan Leader / Atasan
                </span>
                <span class="block text-xs text-gray-400 mt-0.5">
                  Karyawan dengan jabatan ini dapat menyetujui (approve/reject) pengajuan cuti staf satu departemennya. Jika satu departemen memiliki lebih dari 1 leader, semua leader memiliki akses approval.
                </span>
              </div>
            </label>
          </div>

          <div class="flex items-center gap-3">
            <button
              type="submit"
              class="px-5 py-3 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:from-emerald-400 hover:to-teal-500 transition duration-300 cursor-pointer"
            >
              Simpan Jabatan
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
