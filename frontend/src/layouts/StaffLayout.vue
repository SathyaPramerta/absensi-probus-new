<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import PwaInstallBanner from '@/components/PwaInstallBanner.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const pendingApprovalsCount = ref(0)
const myPendingLeave = ref(false)
const mobileAccountOpen = ref(false)

const isDashboardActive = computed(() => route.name === 'dashboard')
const isLeavesActive = computed(() => route.name === 'leaves.index')
const isSupervisorActive = computed(() => route.name === 'supervisor.leaves')

async function loadNavIndicators() {
  if (!auth.token) return
  try {
    if (auth.isLeader) {
      const res = await apiRequest('/supervisor/leaves?status=pending', { token: auth.token })
      pendingApprovalsCount.value = Array.isArray(res?.data?.requests) ? res.data.requests.length : 0
    } else {
      const res = await apiRequest('/staff/leaves', { token: auth.token })
      const list = Array.isArray(res?.data?.requests) ? res.data.requests : []
      myPendingLeave.value = list.some((item) => item.status === 'pending')
    }
  } catch {
    // Abaikan error indikator nav agar layout tetap tampil mulus
  }
}

function toggleMobileAccount() {
  mobileAccountOpen.value = !mobileAccountOpen.value
}

function closeMobileAccount() {
  mobileAccountOpen.value = false
}

function handleLogout() {
  closeMobileAccount()
  auth.logout()
  router.push({ name: 'login' })
}

onMounted(() => {
  document.documentElement.style.colorScheme = 'light'
  document.body.classList.add('staff-portal-body')
  loadNavIndicators()
})

onUnmounted(() => {
  document.body.classList.remove('staff-portal-body')
})
</script>

<template>
  <div class="min-h-screen bg-linear-to-br from-slate-50 via-blue-50 to-white text-slate-800 pb-20 md:pb-0">
    <!-- Top Navigation Bar -->
    <nav class="backdrop-blur-xl bg-white/90 border-b border-gray-200 sticky top-0 z-40 shadow-sm">
      <div class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
        <div class="flex items-center justify-center md:justify-between h-14 md:h-16">
          <!-- Brand + Desktop Tabs -->
          <div class="flex items-center gap-6 sm:gap-8">
            <router-link :to="{ name: 'dashboard' }" class="flex items-center gap-3">
              <img src="/logoprobuss.png" alt="Logo Absensi" class="w-8 h-8 object-contain rounded-lg shadow-sm" />
              <span class="text-gray-900 font-bold text-base tracking-tight">Sistem Absensi</span>
            </router-link>

            <div class="hidden md:flex items-center gap-1.5 text-sm">
              <router-link
                :to="{ name: 'dashboard' }"
                :class="[
                  'px-3.5 py-2 rounded-xl transition duration-200 flex items-center gap-2',
                  isDashboardActive
                    ? 'bg-blue-600 text-white font-semibold shadow-sm'
                    : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100',
                ]"
              >
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                <span>Presensi</span>
              </router-link>

              <router-link
                :to="{ name: 'leaves.index' }"
                :class="[
                  'px-3.5 py-2 rounded-xl transition duration-200 flex items-center gap-2',
                  isLeavesActive
                    ? 'bg-blue-600 text-white font-semibold shadow-sm'
                    : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100',
                ]"
              >
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                </svg>
                <span>Pengajuan Cuti</span>
              </router-link>

              <router-link
                v-if="auth.isLeader"
                :to="{ name: 'supervisor.leaves' }"
                :class="[
                  'px-3.5 py-2 rounded-xl transition duration-200 flex items-center gap-2',
                  isSupervisorActive
                    ? 'bg-blue-600 text-white font-semibold shadow-sm'
                    : 'text-gray-600 hover:text-gray-900 hover:bg-gray-100',
                ]"
              >
                <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                <span>Persetujuan Tim</span>
                <span
                  v-if="pendingApprovalsCount > 0"
                  class="inline-flex items-center justify-center px-1.5 py-0.5 text-xs font-bold leading-none text-white bg-rose-500 rounded-full animate-pulse"
                >
                  {{ pendingApprovalsCount }}
                </span>
              </router-link>
            </div>
          </div>

          <!-- Right: Desktop User Info & Actions -->
          <div class="hidden md:flex items-center gap-3">
            <div class="flex flex-col text-right">
              <span class="text-xs font-semibold text-gray-800 leading-tight">
                {{ auth.user?.name }}
                <span v-if="auth.isLeader" class="text-amber-600 font-medium ml-1">(Leader)</span>
              </span>
            </div>

            <router-link
              :to="{ name: 'pin.edit' }"
              class="p-2 rounded-lg bg-gray-100 text-gray-600 hover:text-gray-900 hover:bg-gray-200 transition duration-200"
              title="Ubah PIN"
            >
              <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m-2 4a5 5 0 11-4-4l6-6h3v3l-5 5z" />
              </svg>
            </router-link>

            <button
              type="button"
              id="btn-logout-user"
              class="px-4 py-2 rounded-lg bg-gray-100 border border-gray-200 text-gray-600 text-sm font-medium hover:bg-rose-50 hover:border-rose-200 hover:text-rose-600 transition-all duration-200 cursor-pointer"
              @click="handleLogout"
            >
              Logout
            </button>
          </div>
        </div>
      </div>

      <!-- Mobile Notification Bar -->
      <div
        v-if="auth.isLeader && pendingApprovalsCount > 0"
        class="md:hidden bg-linear-to-r from-blue-600 via-indigo-600 to-purple-600 text-white shadow-md border-t border-white/20"
      >
        <router-link :to="{ name: 'supervisor.leaves' }" class="flex items-center justify-between px-4 py-2.5 hover:opacity-95 transition">
          <div class="flex items-center gap-2.5 min-w-0">
            <span class="relative flex h-2.5 w-2.5 shrink-0">
              <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-white opacity-80"></span>
              <span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-white"></span>
            </span>
            <div class="flex items-center gap-1.5 text-xs font-semibold truncate">
              <span class="truncate">Ada <strong>{{ pendingApprovalsCount }}</strong> request cuti tim menanti persetujuan</span>
            </div>
          </div>
          <span class="flex items-center gap-1 text-[11px] font-bold bg-white/25 backdrop-blur-sm px-2.5 py-1 rounded-lg border border-white/30 whitespace-nowrap ml-2 shadow-xs">
            Tinjau &rarr;
          </span>
        </router-link>
      </div>

      <div
        v-else-if="!auth.isLeader && myPendingLeave"
        class="md:hidden bg-linear-to-r from-blue-600 via-indigo-600 to-purple-600 text-white shadow-md border-t border-white/20"
      >
        <router-link :to="{ name: 'leaves.index' }" class="flex items-center justify-between px-4 py-2.5 hover:opacity-95 transition">
          <div class="flex items-center gap-2.5 min-w-0">
            <span class="relative flex h-2.5 w-2.5 shrink-0">
              <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-white opacity-80"></span>
              <span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-white"></span>
            </span>
            <div class="flex items-center gap-1.5 text-xs font-semibold truncate">
              <span class="truncate">Pengajuan cuti Anda sedang menunggu review Leader</span>
            </div>
          </div>
          <span class="flex items-center gap-1 text-[11px] font-bold bg-white/25 backdrop-blur-sm px-2.5 py-1 rounded-lg border border-white/30 whitespace-nowrap ml-2 shadow-xs">
            Status &rarr;
          </span>
        </router-link>
      </div>
    </nav>

    <!-- Main Content -->
    <main class="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-8">
      <slot />
    </main>

    <!-- Mobile Bottom Navigation & Account Sheet -->
    <div class="md:hidden">
      <div
        v-if="mobileAccountOpen"
        class="staff-account-sheet-backdrop"
        @click="closeMobileAccount"
      ></div>

      <div v-if="mobileAccountOpen" class="staff-account-sheet">
        <div class="flex items-center justify-between gap-3 pb-3 mb-3 border-b border-gray-100">
          <div class="min-w-0">
            <div class="text-sm font-bold text-gray-900 truncate">
              {{ auth.user?.name }}
              <span v-if="auth.isLeader" class="text-amber-600 font-semibold ml-1">(Leader)</span>
            </div>
          </div>
          <button
            type="button"
            class="p-1.5 rounded-lg text-gray-400 hover:text-gray-700 hover:bg-gray-100"
            aria-label="Tutup"
            @click="closeMobileAccount"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <div class="space-y-2">
          <router-link
            :to="{ name: 'pin.edit' }"
            class="flex items-center justify-between w-full px-3.5 py-2.5 rounded-xl bg-slate-50 hover:bg-slate-100 border border-gray-200 text-gray-700 text-xs font-semibold transition"
            @click="closeMobileAccount"
          >
            <span class="flex items-center gap-2.5">
              <svg class="w-4 h-4 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 7a2 2 0 012 2m-2 4a5 5 0 11-4-4l6-6h3v3l-5 5z" />
              </svg>
              <span>Ganti PIN</span>
            </span>
            <svg class="w-4 h-4 text-gray-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 5l7 7-7 7" />
            </svg>
          </router-link>

          <button
            type="button"
            class="flex items-center justify-center gap-2 w-full px-3.5 py-2.5 rounded-xl bg-rose-50 hover:bg-rose-100 border border-rose-200 text-rose-600 text-xs font-bold transition cursor-pointer"
            @click="handleLogout"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
            </svg>
            <span>Logout</span>
          </button>
        </div>
      </div>

      <nav class="staff-bottom-nav" aria-label="Navigasi Utama Mobile">
        <div :class="['staff-bottom-grid', auth.isLeader ? 'grid-cols-4' : 'grid-cols-3']">
          <router-link
            :to="{ name: 'dashboard' }"
            :class="['staff-bottom-item', { 'is-active': isDashboardActive }]"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <span>Presensi</span>
          </router-link>

          <router-link
            :to="{ name: 'leaves.index' }"
            :class="['staff-bottom-item', { 'is-active': isLeavesActive }]"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
            </svg>
            <span>Cuti</span>
            <span v-if="myPendingLeave" class="staff-bottom-dot" title="Pengajuan menunggu review"></span>
          </router-link>

          <router-link
            v-if="auth.isLeader"
            :to="{ name: 'supervisor.leaves' }"
            :class="['staff-bottom-item', { 'is-active': isSupervisorActive }]"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z" />
            </svg>
            <span>Tim</span>
            <span v-if="pendingApprovalsCount > 0" class="staff-bottom-badge">{{ pendingApprovalsCount }}</span>
          </router-link>

          <button
            type="button"
            :class="['staff-bottom-item', { 'is-active': mobileAccountOpen }]"
            @click="toggleMobileAccount"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
            </svg>
            <span>Akun</span>
          </button>
        </div>
      </nav>
    </div>

    <PwaInstallBanner />
  </div>
</template>

<style scoped>
.staff-bottom-nav {
  position: fixed;
  left: 0;
  right: 0;
  bottom: 0;
  z-index: 40;
  background: rgba(255, 255, 255, 0.95);
  backdrop-filter: blur(16px);
  -webkit-backdrop-filter: blur(16px);
  border-top: 1px solid #e2e8f0;
  box-shadow: 0 -6px 24px rgba(15, 23, 42, 0.06);
  padding-bottom: env(safe-area-inset-bottom, 0px);
}

.staff-bottom-grid {
  display: grid;
  max-width: 560px;
  margin: 0 auto;
  height: 64px;
}

.staff-bottom-item {
  position: relative;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 3px;
  font-size: 11px;
  font-weight: 500;
  color: #64748b;
  background: transparent;
  border: none;
  padding: 6px 4px;
  text-decoration: none;
  cursor: pointer;
  transition: color 0.15s ease;
}

.staff-bottom-item.is-active {
  color: #2563eb;
  font-weight: 700;
}

.staff-bottom-item.is-active::before {
  content: "";
  position: absolute;
  top: 0;
  left: 24%;
  right: 24%;
  height: 3px;
  border-radius: 0 0 999px 999px;
  background: #2563eb;
}

.staff-bottom-badge {
  position: absolute;
  top: 6px;
  right: calc(50% - 18px);
  min-width: 17px;
  height: 17px;
  padding: 0 4px;
  border-radius: 999px;
  background: #f43f5e;
  color: #ffffff;
  font-size: 10px;
  font-weight: 700;
  line-height: 17px;
  text-align: center;
  border: 1.5px solid #ffffff;
}

.staff-bottom-dot {
  position: absolute;
  top: 9px;
  right: calc(50% - 13px);
  width: 8px;
  height: 8px;
  border-radius: 999px;
  background: #f59e0b;
  border: 1.5px solid #ffffff;
}

.staff-account-sheet-backdrop {
  position: fixed;
  inset: 0;
  z-index: 44;
  background: rgba(15, 23, 42, 0.35);
  backdrop-filter: blur(2px);
}

.staff-account-sheet {
  position: fixed;
  left: 12px;
  right: 12px;
  bottom: calc(74px + env(safe-area-inset-bottom, 0px));
  max-width: 420px;
  margin: 0 auto;
  z-index: 45;
  background: #ffffff;
  border: 1px solid #e2e8f0;
  border-radius: 20px;
  padding: 16px;
  box-shadow: 0 20px 45px rgba(15, 23, 42, 0.16);
}
</style>
