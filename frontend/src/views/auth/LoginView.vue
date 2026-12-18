<script setup>
import { nextTick, onMounted, onUnmounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import PwaInstallBanner from '@/components/PwaInstallBanner.vue'
import { useAuthStore } from '@/stores/auth'

const router = useRouter()
const auth = useAuthStore()

const email = ref('')
const pin = ref('')
const remember = ref(true)
const step = ref('email')
const loading = ref(false)
const emailError = ref('')
const pinError = ref('')
const shaking = ref(false)
const emailInputRef = ref(null)

function goToPin() {
  emailError.value = ''
  const trimmed = email.value.trim()
  if (!trimmed || !emailInputRef.value?.checkValidity()) {
    emailInputRef.value?.focus()
    emailInputRef.value?.reportValidity()
    return
  }
  email.value = trimmed
  step.value = 'pin'
}

function goToEmail() {
  pin.value = ''
  pinError.value = ''
  step.value = 'email'
  nextTick(() => {
    emailInputRef.value?.focus()
  })
}

function triggerShake() {
  shaking.value = true
  setTimeout(() => {
    shaking.value = false
  }, 400)
}

async function submitLogin() {
  if (loading.value || pin.value.length !== 6) return
  pinError.value = ''
  loading.value = true
  try {
    await auth.loginStaff({ email: email.value, pin: pin.value })
    router.push({ name: 'dashboard' })
  } catch (err) {
    pinError.value = err.message || 'Email atau PIN salah.'
    pin.value = ''
    triggerShake()
  } finally {
    loading.value = false
  }
}

function addDigit(digit) {
  if (step.value !== 'pin' || loading.value) return
  if (pin.value.length < 6) {
    pin.value += digit
    if (pin.value.length === 6) {
      setTimeout(() => {
        submitLogin()
      }, 220)
    }
  }
}

function removeDigit() {
  if (step.value !== 'pin' || loading.value) return
  if (pin.value.length > 0) {
    pin.value = pin.value.slice(0, -1)
  }
}

function handleKeydown(e) {
  if (step.value === 'email' && e.key === 'Enter') {
    e.preventDefault()
    goToPin()
    return
  }
  if (step.value === 'pin') {
    if (e.key >= '0' && e.key <= '9') {
      addDigit(e.key)
    } else if (e.key === 'Backspace') {
      e.preventDefault()
      removeDigit()
    } else if (e.key === 'Escape') {
      goToEmail()
    }
  }
}

onMounted(() => {
  document.documentElement.style.colorScheme = 'light'
  document.addEventListener('keydown', handleKeydown)
})

onUnmounted(() => {
  document.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <div class="min-h-screen flex items-center justify-center bg-linear-to-br from-slate-50 via-blue-50 to-white relative overflow-hidden">
    <!-- Decorative background elements -->
    <div class="absolute inset-0 overflow-hidden pointer-events-none">
      <div class="absolute -top-40 -right-40 w-80 h-80 bg-blue-400/20 rounded-full filter blur-3xl"></div>
      <div class="absolute -bottom-40 -left-40 w-80 h-80 bg-sky-400/20 rounded-full filter blur-3xl"></div>
      <div class="absolute top-1/2 left-1/2 transform -translate-x-1/2 -translate-y-1/2 w-96 h-96 bg-blue-300/10 rounded-full filter blur-3xl"></div>
    </div>

    <!-- Login Card -->
    <div class="relative z-10 w-full max-w-md mx-4 sm:mx-auto">
      <div class="backdrop-blur-md bg-white/90 border border-gray-200 rounded-2xl shadow-2xl shadow-blue-500/10 p-6 sm:p-8 md:p-10 relative overflow-hidden">
        <form class="relative" @submit.prevent>
          <!-- STEP 1: EMAIL -->
          <div :class="['step-container', step === 'email' ? 'step-visible' : 'step-hidden']">
            <div class="text-center mb-8">
              <div class="inline-flex items-center justify-center w-16 h-16 rounded-2xl bg-linear-to-br from-blue-500 to-blue-600 shadow-lg shadow-blue-500/30 mb-4">
                <img src="/logoprobuss.png" alt="Logo" class="w-10 h-10 object-contain" />
              </div>
              <h1 class="text-2xl sm:text-3xl font-bold text-gray-800 mb-2">Staff Login</h1>
              <p class="text-sm text-gray-500">Masukkan email Anda untuk melanjutkan</p>
            </div>

            <div v-if="emailError" class="mb-6 p-4 rounded-xl bg-red-50 border border-red-200">
              <div class="flex items-center gap-2">
                <svg class="w-5 h-5 text-red-500 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                </svg>
                <p class="text-sm text-red-600">{{ emailError }}</p>
              </div>
            </div>

            <div class="mb-6">
              <label for="email" class="block text-sm font-medium text-gray-600 mb-2">Email</label>
              <div class="relative">
                <div class="absolute inset-y-0 left-0 pl-4 flex items-center pointer-events-none">
                  <svg class="w-5 h-5 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                  </svg>
                </div>
                <input
                  id="email"
                  ref="emailInputRef"
                  v-model="email"
                  type="email"
                  required
                  autocomplete="email"
                  autofocus
                  placeholder="nama@perusahaan.com"
                  class="w-full pl-12 pr-4 py-3 sm:py-3.5 rounded-xl bg-gray-50 border border-gray-200 text-gray-800 placeholder-gray-400 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent transition-all duration-300 text-sm sm:text-base"
                />
              </div>
            </div>

            <button
              type="button"
              id="btn-next"
              class="w-full py-3 sm:py-3.5 px-6 rounded-xl bg-linear-to-r from-blue-500 to-blue-600 text-white font-semibold text-sm sm:text-base shadow-lg shadow-blue-500/30 hover:shadow-blue-500/50 hover:from-blue-400 hover:to-blue-500 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 focus:ring-offset-white transform hover:-translate-y-0.5 active:translate-y-0 transition-all duration-300 cursor-pointer"
              @click="goToPin"
            >
              Lanjut
            </button>
          </div>

          <!-- STEP 2: PIN -->
          <div :class="['step-container', step === 'pin' ? 'step-visible' : 'step-hidden']">
            <div class="text-center mb-4">
              <div class="inline-flex items-center justify-center w-14 h-14 rounded-2xl bg-linear-to-br from-blue-500 to-blue-600 shadow-lg shadow-blue-500/30 mb-3">
                <svg class="w-7 h-7 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
                </svg>
              </div>
              <h2 class="text-xl sm:text-2xl font-bold text-gray-800 mb-1">Masukkan PIN</h2>
              <p class="text-sm text-gray-500">{{ email }}</p>
            </div>

            <button
              type="button"
              class="flex items-center gap-1 text-sm text-blue-500 hover:text-blue-600 transition-colors mb-4 cursor-pointer"
              @click="goToEmail"
            >
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 19l-7-7 7-7" />
              </svg>
              Ganti email
            </button>

            <div v-if="pinError" class="mb-4 p-4 rounded-xl bg-red-50 border border-red-200">
              <div class="flex items-center gap-2">
                <svg class="w-5 h-5 text-red-500 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
                </svg>
                <p class="text-sm text-red-600">{{ pinError }}</p>
              </div>
            </div>

            <!-- PIN Dots -->
            <div :class="['flex items-center justify-center gap-4 sm:gap-5 py-4 mb-2', { shake: shaking }]">
              <div
                v-for="idx in 6"
                :key="idx"
                :class="['pin-dot', { filled: idx <= pin.length }]"
              ></div>
            </div>

            <p v-if="loading" class="text-center text-xs font-medium text-blue-600 mb-2">Memverifikasi PIN...</p>

            <!-- Numpad -->
            <div class="flex flex-col items-center gap-2 sm:gap-3 mb-4">
              <div class="flex items-center justify-center gap-4 sm:gap-6">
                <button type="button" class="numpad-btn" @click="addDigit('1')">1</button>
                <button type="button" class="numpad-btn" @click="addDigit('2')">2</button>
                <button type="button" class="numpad-btn" @click="addDigit('3')">3</button>
              </div>
              <div class="flex items-center justify-center gap-4 sm:gap-6">
                <button type="button" class="numpad-btn" @click="addDigit('4')">4</button>
                <button type="button" class="numpad-btn" @click="addDigit('5')">5</button>
                <button type="button" class="numpad-btn" @click="addDigit('6')">6</button>
              </div>
              <div class="flex items-center justify-center gap-4 sm:gap-6">
                <button type="button" class="numpad-btn" @click="addDigit('7')">7</button>
                <button type="button" class="numpad-btn" @click="addDigit('8')">8</button>
                <button type="button" class="numpad-btn" @click="addDigit('9')">9</button>
              </div>
              <div class="flex items-center justify-center gap-4 sm:gap-6">
                <div class="numpad-btn" style="visibility: hidden;"></div>
                <button type="button" class="numpad-btn" @click="addDigit('0')">0</button>
                <button type="button" class="numpad-btn" aria-label="Hapus digit" @click="removeDigit">
                  <svg class="w-7 h-7 text-gray-500" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                    <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 14l2-2m0 0l2-2m-2 2l-2-2m2 2l2 2M3 12l7-7 12 0 0 14-12 0-7-7z" />
                  </svg>
                </button>
              </div>
            </div>

            <!-- Remember Me -->
            <div class="flex items-center justify-center">
              <label class="flex items-center gap-2 cursor-pointer">
                <input
                  v-model="remember"
                  type="checkbox"
                  class="w-4 h-4 rounded border-gray-300 bg-gray-50 text-blue-500 focus:ring-blue-500 focus:ring-offset-0"
                />
                <span class="text-sm text-gray-500">Ingat saya di perangkat ini</span>
              </label>
            </div>
          </div>
        </form>
      </div>
    </div>

    <PwaInstallBanner />
  </div>
</template>

<style scoped>
.pin-dot {
  width: 18px;
  height: 18px;
  border-radius: 50%;
  background-color: #d1d5db;
  transition: transform 0.15s cubic-bezier(0.4, 0, 0.2, 1), background-color 0.15s cubic-bezier(0.4, 0, 0.2, 1);
  transform: translateZ(0);
}

.pin-dot.filled {
  background-color: #3b82f6;
  transform: scale(1.15) translateZ(0);
}

.numpad-btn {
  width: 72px;
  height: 72px;
  border-radius: 50%;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 1.5rem;
  font-weight: 600;
  color: #374151;
  background: transparent;
  border: none;
  cursor: pointer;
  transition: transform 0.1s cubic-bezier(0.4, 0, 0.2, 1), background-color 0.1s cubic-bezier(0.4, 0, 0.2, 1);
  user-select: none;
  -webkit-tap-highlight-color: transparent;
  touch-action: manipulation;
  transform: translateZ(0);
}

@media (hover: hover) and (pointer: fine) {
  .numpad-btn:hover {
    background-color: #e5e7eb;
  }
}

.numpad-btn:active {
  background-color: #d1d5db;
  transform: scale(0.92) translateZ(0);
}

@media (min-width: 640px) {
  .numpad-btn {
    width: 80px;
    height: 80px;
    font-size: 1.75rem;
  }
}

.step-container {
  transition: opacity 0.25s cubic-bezier(0.4, 0, 0.2, 1), transform 0.25s cubic-bezier(0.4, 0, 0.2, 1);
}

.step-hidden {
  opacity: 0;
  transform: translateX(30px) translateZ(0);
  pointer-events: none;
  position: absolute;
  top: 0;
  left: 0;
  width: 100%;
}

.step-visible {
  opacity: 1;
  transform: translateX(0) translateZ(0);
}

.shake {
  animation: shake 0.4s cubic-bezier(0.36, 0.07, 0.19, 0.97);
}

@keyframes shake {
  0%,
  100% {
    transform: translateX(0) translateZ(0);
  }
  20% {
    transform: translateX(-6px) translateZ(0);
  }
  40% {
    transform: translateX(6px) translateZ(0);
  }
  60% {
    transform: translateX(-4px) translateZ(0);
  }
  80% {
    transform: translateX(4px) translateZ(0);
  }
}
</style>
