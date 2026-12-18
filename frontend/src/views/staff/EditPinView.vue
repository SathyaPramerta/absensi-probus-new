<script setup>
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import PwaInstallBanner from '@/components/PwaInstallBanner.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

const currentPin = ref('')
const newPin = ref('')
const confirmPin = ref('')
const loading = ref(false)
const errorMessage = ref('')
const successMessage = ref('')

async function handleSubmit() {
  errorMessage.value = ''
  successMessage.value = ''

  if (newPin.value !== confirmPin.value) {
    errorMessage.value = 'Konfirmasi PIN baru tidak cocok.'
    return
  }

  loading.value = true
  try {
    await apiRequest('/staff/pin', {
      method: 'PUT',
      token: auth.token,
      body: {
        current_pin: currentPin.value,
        new_pin: newPin.value,
      },
    })
    successMessage.value = 'PIN akun Anda berhasil diperbarui.'
    currentPin.value = ''
    newPin.value = ''
    confirmPin.value = ''
    setTimeout(() => router.push({ name: 'dashboard' }), 1000)
  } catch (err) {
    errorMessage.value = err.message || 'Gagal memperbarui PIN.'
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  document.documentElement.style.colorScheme = 'light'
})
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-linear-to-br from-slate-50 via-blue-50 to-white relative overflow-hidden">
    <!-- Decorative background elements -->
    <div class="absolute inset-0 overflow-hidden pointer-events-none">
      <div class="absolute -top-40 -right-40 w-80 h-80 bg-blue-400/20 rounded-full filter blur-3xl"></div>
      <div class="absolute -bottom-40 -left-40 w-80 h-80 bg-sky-400/20 rounded-full filter blur-3xl"></div>
    </div>

    <div class="relative z-10 w-full max-w-md mx-4 sm:mx-auto py-8">
      <!-- Back Button -->
      <router-link
        :to="{ name: 'dashboard' }"
        class="inline-flex items-center gap-1.5 text-sm text-blue-600 hover:text-blue-700 transition duration-200 mb-4 font-semibold"
      >
        <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 19l-7-7m0 0l7-7m-7 7h18" />
        </svg>
        Kembali ke Dashboard
      </router-link>

      <!-- Form Card -->
      <div class="backdrop-blur-xl bg-white/80 border border-gray-200 rounded-2xl shadow-2xl shadow-blue-500/10 p-6 sm:p-8 relative overflow-hidden">
        <div class="text-center mb-6">
          <div class="inline-flex items-center justify-center w-14 h-14 rounded-full bg-blue-50 text-blue-600 mb-3 border border-blue-100">
            <svg class="w-7 h-7" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
            </svg>
          </div>
          <h1 class="text-xl font-bold text-gray-800">Ubah PIN Keamanan</h1>
          <p class="text-xs text-gray-400">PIN baru harus berupa 6 digit angka unik.</p>
        </div>

        <div v-if="errorMessage" class="mb-5 p-3.5 rounded-xl bg-rose-50 border border-rose-200 text-xs text-rose-600 text-center">
          {{ errorMessage }}
        </div>
        <div v-if="successMessage" class="mb-5 p-3.5 rounded-xl bg-emerald-50 border border-emerald-200 text-xs text-emerald-700 text-center">
          {{ successMessage }}
        </div>

        <form class="space-y-5" @submit.prevent="handleSubmit">
          <div>
            <label for="current_pin" class="block text-xs font-semibold text-gray-500 uppercase tracking-wider mb-2">PIN Saat Ini</label>
            <input
              id="current_pin"
              v-model="currentPin"
              type="password"
              pattern="[0-9]*"
              inputmode="numeric"
              maxlength="6"
              placeholder="••••••"
              required
              autofocus
              class="w-full px-4 py-3 rounded-xl bg-gray-50 border border-gray-200 text-gray-800 placeholder-gray-400 focus:outline-none focus:ring-2 focus:border-blue-500 focus:ring-blue-500/20 transition duration-300 text-center font-bold tracking-[0.75em] text-lg"
            />
          </div>

          <div>
            <label for="new_pin" class="block text-xs font-semibold text-gray-500 uppercase tracking-wider mb-2">PIN Baru (6 Angka)</label>
            <input
              id="new_pin"
              v-model="newPin"
              type="password"
              pattern="[0-9]*"
              inputmode="numeric"
              maxlength="6"
              placeholder="••••••"
              required
              class="w-full px-4 py-3 rounded-xl bg-gray-50 border border-gray-200 text-gray-800 placeholder-gray-400 focus:outline-none focus:ring-2 focus:border-blue-500 focus:ring-blue-500/20 transition duration-300 text-center font-bold tracking-[0.75em] text-lg"
            />
          </div>

          <div>
            <label for="new_pin_confirmation" class="block text-xs font-semibold text-gray-500 uppercase tracking-wider mb-2">Konfirmasi PIN Baru</label>
            <input
              id="new_pin_confirmation"
              v-model="confirmPin"
              type="password"
              pattern="[0-9]*"
              inputmode="numeric"
              maxlength="6"
              placeholder="••••••"
              required
              class="w-full px-4 py-3 rounded-xl bg-gray-50 border border-gray-200 text-gray-800 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-blue-500/20 focus:border-blue-500 transition duration-300 text-center font-bold tracking-[0.75em] text-lg"
            />
          </div>

          <button
            type="submit"
            :disabled="loading"
            class="w-full py-3.5 px-6 rounded-xl bg-linear-to-r from-blue-500 to-blue-600 text-white font-semibold text-base shadow-lg shadow-blue-500/30 hover:shadow-blue-500/50 hover:from-blue-400 hover:to-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 focus:ring-offset-white transform hover:-translate-y-0.5 active:translate-y-0 transition-all duration-300 flex items-center justify-center gap-2 disabled:opacity-60 cursor-pointer"
          >
            {{ loading ? 'Menyimpan...' : 'Simpan PIN Baru' }}
          </button>
        </form>
      </div>
    </div>

    <PwaInstallBanner />
  </div>
</template>
