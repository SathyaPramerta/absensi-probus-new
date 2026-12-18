<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

const currentPassword = ref('')
const newPassword = ref('')
const confirmPassword = ref('')
const loading = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

async function handleSubmit() {
  errorMessage.value = ''
  successMessage.value = ''

  if (newPassword.value !== confirmPassword.value) {
    errorMessage.value = 'Konfirmasi password baru tidak cocok.'
    return
  }

  loading.value = true
  try {
    await apiRequest('/admin/password', {
      method: 'PUT',
      token: auth.token,
      body: {
        current_password: currentPassword.value,
        new_password: newPassword.value,
      },
    })
    successMessage.value = 'Password admin berhasil diperbarui.'
    currentPassword.value = ''
    newPassword.value = ''
    confirmPassword.value = ''
    setTimeout(() => router.push({ name: 'admin.dashboard' }), 1000)
  } catch (err) {
    errorMessage.value = err.message || 'Gagal memperbarui password admin.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <AdminLayout>
    <!-- Header Section -->
    <div class="flex items-center gap-4 mb-8">
      <router-link
        :to="{ name: 'admin.dashboard' }"
        class="p-2 rounded-lg bg-white/5 border border-white/10 text-gray-400 hover:text-white hover:bg-white/10 transition duration-200"
        title="Kembali"
      >
        <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" />
        </svg>
      </router-link>
      <div>
        <h1 class="text-2xl sm:text-3xl font-bold text-white mb-2">
          Ganti Password 🔒
        </h1>
        <p class="text-gray-400 text-sm sm:text-base">
          Perbarui kata sandi administrator Anda secara berkala untuk menjaga keamanan akun.
        </p>
      </div>
    </div>

    <!-- Form Card -->
    <div class="max-w-xl">
      <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-6 sm:p-8 shadow-xl">
        <div
          v-if="errorMessage"
          class="mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm flex items-center gap-2"
        >
          <svg class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
          </svg>
          <span>{{ errorMessage }}</span>
        </div>

        <div
          v-if="successMessage"
          class="mb-6 p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-sm"
        >
          {{ successMessage }}
        </div>

        <form @submit.prevent="handleSubmit">
          <div class="mb-6">
            <label for="current_password" class="block text-sm font-semibold text-gray-300 mb-2">Password Saat Ini</label>
            <input
              id="current_password"
              v-model="currentPassword"
              type="password"
              placeholder="Masukkan password saat ini"
              required
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:border-emerald-500 focus:ring-emerald-500/20 transition duration-300"
            />
          </div>

          <div class="mb-6">
            <label for="new_password" class="block text-sm font-semibold text-gray-300 mb-2">Password Baru</label>
            <input
              id="new_password"
              v-model="newPassword"
              type="password"
              minlength="6"
              placeholder="Minimal 6 karakter"
              required
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:border-emerald-500 focus:ring-emerald-500/20 transition duration-300"
            />
          </div>

          <div class="mb-8">
            <label for="new_password_confirmation" class="block text-sm font-semibold text-gray-300 mb-2">Konfirmasi Password Baru</label>
            <input
              id="new_password_confirmation"
              v-model="confirmPassword"
              type="password"
              minlength="6"
              placeholder="Ulangi password baru"
              required
              class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:ring-2 focus:border-emerald-500 focus:ring-emerald-500/20 transition duration-300"
            />
          </div>

          <div class="flex items-center gap-3">
            <button
              type="submit"
              :disabled="loading"
              class="px-5 py-3 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:shadow-emerald-500/40 hover:from-emerald-400 hover:to-teal-500 transition duration-300 disabled:opacity-60 cursor-pointer"
            >
              {{ loading ? 'Menyimpan...' : 'Perbarui Password' }}
            </button>
            <router-link
              :to="{ name: 'admin.dashboard' }"
              class="px-5 py-3 rounded-xl bg-white/5 border border-white/10 text-gray-300 font-semibold text-sm hover:bg-white/10 hover:text-white transition duration-300 text-center"
            >
              Batal
            </router-link>
          </div>
        </form>
      </div>
    </div>
  </AdminLayout>
</template>
