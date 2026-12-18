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
const modal = ref({ open: false, id: null, title: '', content: '', is_active: true })

async function load() {
  error.value = ''
  try {
    const res = await apiRequest('/admin/reminders', { token: auth.token })
    items.value = res.data || []
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

function openForm(item = null) {
  modal.value = {
    open: true,
    id: item?.id || null,
    title: item?.title || '',
    content: item?.content || '',
    is_active: item ? Boolean(item.is_active) : true,
  }
}

async function save() {
  error.value = ''
  success.value = ''
  try {
    const url = modal.value.id ? `/admin/reminders/${modal.value.id}` : '/admin/reminders'
    const method = modal.value.id ? 'PUT' : 'POST'
    const res = await apiRequest(url, {
      method,
      token: auth.token,
      body: { title: modal.value.title, content: modal.value.content, is_active: modal.value.is_active },
    })
    modal.value.open = false
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

async function remove(item) {
  if (!window.confirm('Apakah Anda yakin ingin menghapus pengumuman ini?')) return
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest(`/admin/reminders/${item.id}`, { method: 'DELETE', token: auth.token })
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
          Pengumuman Kantor 📢
        </h1>
        <p class="text-gray-400 text-sm sm:text-base">Kelola daftar pengumuman atau pengingat yang akan muncul setelah presensi staff.</p>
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
          Tambah Pengumuman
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
              <th class="px-6 py-4">Judul Pengumuman</th>
              <th class="px-6 py-4">Isi Pengumuman</th>
              <th class="px-6 py-4 w-32 text-center">Status</th>
              <th class="px-6 py-4 w-44 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/5 text-sm text-gray-300">
            <tr v-if="loading">
              <td colspan="4" class="px-6 py-12 text-center text-gray-500">Memuat pengumuman...</td>
            </tr>
            <tr v-for="r in items" :key="r.id" class="hover:bg-white/5 transition-all duration-200">
              <td class="px-6 py-4 font-semibold text-white truncate max-w-[200px]">{{ r.title }}</td>
              <td class="px-6 py-4 text-gray-400 truncate max-w-[350px]">{{ r.content }}</td>
              <td class="px-6 py-4 text-center">
                <span
                  v-if="r.is_active"
                  class="inline-flex items-center px-2.5 py-1.5 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20"
                >
                  Aktif
                </span>
                <span
                  v-else
                  class="inline-flex items-center px-2.5 py-1.5 rounded-full text-xs font-semibold bg-gray-500/10 text-gray-400 border border-white/5"
                >
                  Nonaktif
                </span>
              </td>
              <td class="px-6 py-4 text-right">
                <div class="flex items-center justify-end gap-2">
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-white/5 border border-white/10 text-gray-400 hover:text-white hover:bg-white/10 transition duration-200 cursor-pointer"
                    title="Edit"
                    @click="openForm(r)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:text-white hover:bg-rose-500 transition duration-200 cursor-pointer"
                    title="Hapus"
                    @click="remove(r)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="!loading && items.length === 0">
              <td colspan="4" class="px-6 py-12 text-center text-gray-500">
                Tidak ada data pengumuman.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal -->
    <div v-if="modal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="w-full max-w-2xl bg-slate-900 border border-white/10 rounded-2xl p-6 sm:p-8 shadow-2xl">
        <h3 class="text-xl font-bold text-white mb-1">
          {{ modal.id ? 'Edit Pengumuman 📢' : 'Tambah Pengumuman 📢' }}
        </h3>
        <p class="text-xs text-gray-400 mb-6">
          Buat atau perbarui pengumuman yang akan ditampilkan ke staff setelah presensi.
        </p>

        <form class="space-y-6" @submit.prevent="save">
          <div>
            <label class="block text-sm font-semibold text-gray-300 mb-2">Judul Pengumuman</label>
            <input
              v-model="modal.title"
              type="text"
              required
              placeholder="Misal: Perubahan Jam Kerja Selama Ramadhan..."
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition duration-300"
            />
          </div>

          <div>
            <label class="block text-sm font-semibold text-gray-300 mb-2">Isi Pengumuman</label>
            <textarea
              v-model="modal.content"
              rows="6"
              required
              placeholder="Tuliskan detail pengumuman secara rinci di sini..."
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 focus:ring-2 focus:ring-emerald-500/20 transition duration-300"
            ></textarea>
          </div>

          <div>
            <label class="flex items-center gap-3 cursor-pointer group">
              <input
                v-model="modal.is_active"
                type="checkbox"
                class="w-4 h-4 rounded text-emerald-500 bg-slate-900/50 border-white/10 focus:ring-emerald-500/20 cursor-pointer"
              />
              <span class="text-sm font-medium text-gray-300 group-hover:text-white transition duration-200">
                Aktifkan Pengumuman ini (staff akan melihat pengumuman setelah presensi)
              </span>
            </label>
          </div>

          <div class="flex items-center gap-3">
            <button
              type="submit"
              class="px-5 py-3 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:from-emerald-400 hover:to-teal-500 transition duration-300 cursor-pointer"
            >
              Simpan Pengumuman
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
