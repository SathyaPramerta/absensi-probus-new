<script setup>
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()

const sidebarOpen = ref(false)
const pendingLeavesCount = ref(0)

const todayLabel = computed(() => {
  return new Intl.DateTimeFormat('id-ID', {
    weekday: 'long',
    day: '2-digit',
    month: 'long',
    year: 'numeric',
  }).format(new Date())
})

const adminInitial = computed(() => {
  const name = auth.user?.name || auth.user?.email || 'A'
  return name.charAt(0).toUpperCase()
})

const menuGroups = [
  {
    title: 'Menu Utama',
    items: [
      { name: 'admin.dashboard', label: 'Dashboard', icon: 'home' },
      { name: 'admin.attendances', label: 'Presensi Harian', icon: 'clock' },
      { name: 'admin.leaves', label: 'Data Cuti Staf', icon: 'calendar', badge: true },
    ],
  },
  {
    title: 'Operasional',
    items: [
      { name: 'admin.public-holidays', label: 'Hari Libur (PH)', icon: 'sparkles' },
      { name: 'admin.reminders', label: 'Pengumuman', icon: 'megaphone' },
      { name: 'admin.work-schedules', label: 'Jadwal Kerja', icon: 'collection' },
      { name: 'admin.office-locations', label: 'Lokasi Kantor (GPS)', icon: 'pin' },
    ],
  },
  {
    title: 'Master Karyawan',
    items: [
      { name: 'admin.departments', label: 'Departemen', icon: 'building' },
      { name: 'admin.positions', label: 'Jabatan & Peran', icon: 'briefcase' },
      { name: 'admin.users', label: 'Data Staff', icon: 'users' },
    ],
  },
]

async function loadPendingLeavesCount() {
  if (!auth.token) return
  try {
    const res = await apiRequest('/admin/leaves?status=pending', { token: auth.token })
    const items = res?.data?.leaves || []
    pendingLeavesCount.value = Array.isArray(items) ? items.length : 0
  } catch {
    // Abaikan jika gagal memuat badge
  }
}

function handleKeydown(e) {
  if (e.key === 'Escape' && sidebarOpen.value) {
    sidebarOpen.value = false
  }
}

function handleLogout() {
  auth.logout()
  router.push({ name: 'admin.login' })
}

onMounted(() => {
  document.documentElement.style.colorScheme = 'dark'
  document.addEventListener('keydown', handleKeydown)
  loadPendingLeavesCount()
})

onUnmounted(() => {
  document.documentElement.style.colorScheme = ''
  document.removeEventListener('keydown', handleKeydown)
})
</script>

<template>
  <div class="min-h-screen bg-slate-950 text-gray-100 antialiased flex">
    <!-- Mobile Sidebar Backdrop Overlay -->
    <div
      v-if="sidebarOpen"
      class="fixed inset-0 bg-slate-950/80 backdrop-blur-sm z-40 md:hidden transition-opacity duration-300"
      @click="sidebarOpen = false"
    ></div>

    <!-- Left Sidebar -->
    <aside
      :class="[
        'fixed inset-y-0 left-0 z-50 w-64 bg-slate-900 border-r border-white/10 flex flex-col transform transition-transform duration-300 ease-in-out md:sticky md:top-0 md:h-screen shrink-0',
        sidebarOpen ? 'translate-x-0' : '-translate-x-full md:translate-x-0',
      ]"
    >
      <!-- Sidebar Header / Brand -->
      <div class="h-16 px-6 flex items-center justify-between border-b border-white/10 shrink-0">
        <router-link :to="{ name: 'admin.dashboard' }" class="flex items-center gap-3 group" @click="sidebarOpen = false">
          <img
            src="/logoprobuss.png"
            alt="Logo Absensi"
            class="w-8 h-8 object-contain rounded-lg shadow-sm group-hover:scale-105 transition-transform duration-200"
          />
          <div>
            <span class="text-white font-bold text-sm tracking-tight block">Admin Panel</span>
            <span class="text-[10px] text-gray-400 block tracking-wider uppercase font-medium">Sistem Absensi &amp; Cuti</span>
          </div>
        </router-link>
        <button
          type="button"
          class="md:hidden text-gray-400 hover:text-white p-1 rounded-lg hover:bg-white/10 transition"
          @click="sidebarOpen = false"
        >
          <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>

      <!-- Sidebar Navigation Menu -->
      <nav class="flex-1 px-3 py-4 space-y-6 overflow-y-auto sidebar-scroll">
        <div v-for="group in menuGroups" :key="group.title">
          <span class="px-3 text-[10px] font-bold text-gray-400 uppercase tracking-widest block mb-2">
            {{ group.title }}
          </span>
          <div class="space-y-1">
            <router-link
              v-for="item in group.items"
              :key="item.name"
              :to="{ name: item.name }"
              :class="[
                'flex items-center justify-between px-3.5 py-2.5 rounded-xl text-xs font-medium transition duration-200 border-l-2',
                route.name === item.name
                  ? 'bg-emerald-500/15 text-emerald-400 font-semibold border-emerald-500'
                  : 'text-gray-400 hover:text-white hover:bg-white/5 border-transparent',
              ]"
              @click="sidebarOpen = false"
            >
              <div class="flex items-center gap-3">
                <svg v-if="item.icon === 'home'" class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6" />
                </svg>
                <svg v-else-if="item.icon === 'clock'" class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
                </svg>
                <svg v-else-if="item.icon === 'calendar'" class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
                </svg>
                <svg v-else-if="item.icon === 'sparkles'" class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 3v4M3 5h4M6 17v4m-2-2h4m5-16l2.286 6.857L21 12l-5.714 2.143L13 21l-2.286-6.857L5 12l5.714-2.143L13 3z" />
                </svg>
                <svg v-else-if="item.icon === 'megaphone'" class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M11 5.882V19.24a1.76 1.76 0 01-3.417.592l-2.147-6.15M18 13a3 3 0 100-6M5.436 13.683A4.001 4.001 0 017 6h1.832c4.1 0 7.625-1.234 9.168-3v14c-1.543-1.766-5.067-3-9.168-3H7a3.988 3.988 0 01-1.564-.317z" />
                </svg>
                <svg v-else-if="item.icon === 'collection'" class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 11H5m14 0a2 2 0 012 2v6a2 2 0 01-2 2H5a2 2 0 01-2-2v-6a2 2 0 012-2m14 0V9a2 2 0 00-2-2M5 11V9a2 2 0 012-2m0 0V5a2 2 0 012-2h6a2 2 0 012 2v2M7 7h10" />
                </svg>
                <svg v-else-if="item.icon === 'pin'" class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
                </svg>
                <svg v-else-if="item.icon === 'building'" class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 21V5a2 2 0 00-2-2H7a2 2 0 00-2 2v16m14 0h2m-2 0h-5m-9 0H3m2 0h5M9 7h1m-1 4h1m4-4h1m-1 4h1m-5 10v-5a1 1 0 011-1h2a1 1 0 011 1v5m-4 0h4" />
                </svg>
                <svg v-else-if="item.icon === 'briefcase'" class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 13.255A23.931 23.931 0 0112 15c-3.183 0-6.22-.62-9-1.745M16 6V4a2 2 0 00-2-2h-4a2 2 0 00-2 2v2m4 6h.01M5 20h14a2 2 0 002-2V8a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
                </svg>
                <svg v-else class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z" />
                </svg>
                <span>{{ item.label }}</span>
              </div>
              <span
                v-if="item.badge && pendingLeavesCount > 0"
                class="px-1.5 py-0.5 text-[10px] font-bold rounded-full bg-amber-500/20 text-amber-400 border border-amber-500/30"
              >
                {{ pendingLeavesCount }}
              </span>
            </router-link>
          </div>
        </div>
      </nav>

      <!-- Sidebar Footer: Admin Profile & Logout -->
      <div class="p-3 border-t border-white/10 shrink-0 bg-slate-900/60">
        <div class="p-2.5 rounded-xl bg-white/5 border border-white/5 flex items-center justify-between">
          <div class="flex items-center gap-2.5 overflow-hidden">
            <div class="w-8 h-8 rounded-lg bg-emerald-500/20 text-emerald-400 flex items-center justify-center font-bold text-xs shrink-0 border border-emerald-500/30">
              {{ adminInitial }}
            </div>
            <div class="truncate">
              <span class="text-xs font-semibold text-white block truncate">{{ auth.user?.name || auth.user?.email || 'Admin' }}</span>
              <span class="text-[10px] text-gray-400 block truncate">Administrator</span>
            </div>
          </div>

          <button
            type="button"
            class="p-1.5 text-gray-400 hover:text-rose-400 rounded-lg hover:bg-rose-500/10 transition cursor-pointer shrink-0"
            title="Logout"
            @click="handleLogout"
          >
            <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
            </svg>
          </button>
        </div>
      </div>
    </aside>

    <!-- Right Content Area -->
    <div class="flex-1 flex flex-col min-w-0">
      <!-- Top App Bar -->
      <header class="h-16 bg-slate-900/80 backdrop-blur-xl border-b border-white/10 px-4 sm:px-6 lg:px-8 flex items-center justify-between sticky top-0 z-30">
        <div class="flex items-center gap-3">
          <button
            type="button"
            class="md:hidden p-2 rounded-xl text-gray-400 hover:text-white hover:bg-white/5 focus:outline-none transition relative"
            @click="sidebarOpen = true"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16" />
            </svg>
            <span v-if="pendingLeavesCount > 0" class="absolute top-1.5 right-1.5 flex h-2 w-2">
              <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-rose-400 opacity-75"></span>
              <span class="relative inline-flex rounded-full h-2 w-2 bg-rose-500"></span>
            </span>
          </button>
          <div class="text-xs text-gray-400 hidden sm:block">
            <span class="text-white font-medium">Panel Kendali</span> • {{ todayLabel }}
          </div>
        </div>

        <div class="flex items-center gap-3">
          <router-link
            :to="{ name: 'admin.password.edit' }"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-medium text-gray-300 hover:text-white bg-white/5 hover:bg-white/10 border border-white/5 transition"
            title="Ganti Password"
          >
            <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 15v2m-6 4h12a2 2 0 002-2v-6a2 2 0 00-2-2H6a2 2 0 00-2 2v6a2 2 0 002 2zm10-10V7a4 4 0 00-8 0v4h8z" />
            </svg>
            <span class="hidden sm:inline">Ganti Password</span>
          </router-link>

          <button
            type="button"
            class="inline-flex items-center gap-1.5 px-3 py-1.5 rounded-lg text-xs font-semibold text-rose-400 hover:text-white bg-rose-500/10 hover:bg-rose-500 border border-rose-500/20 transition duration-200 cursor-pointer"
            @click="handleLogout"
          >
            <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17 16l4-4m0 0l-4-4m4 4H7m6 4v1a3 3 0 01-3 3H6a3 3 0 01-3-3V7a3 3 0 013-3h4a3 3 0 013 3v1" />
            </svg>
            <span>Logout</span>
          </button>
        </div>
      </header>

      <!-- Mobile Notification Bar -->
      <div
        v-if="pendingLeavesCount > 0"
        class="block md:hidden bg-linear-to-r from-blue-600 via-indigo-600 to-purple-600 text-white shadow-md border-b border-white/10 sticky top-16 z-20"
      >
        <router-link :to="{ name: 'admin.leaves' }" class="flex items-center justify-between px-4 py-2.5 hover:opacity-95 transition">
          <div class="flex items-center gap-2.5 min-w-0">
            <span class="relative flex h-2.5 w-2.5 shrink-0">
              <span class="animate-ping absolute inline-flex h-full w-full rounded-full bg-white opacity-80"></span>
              <span class="relative inline-flex rounded-full h-2.5 w-2.5 bg-white"></span>
            </span>
            <div class="flex items-center gap-1.5 text-xs font-semibold truncate">
              <span>🔔</span>
              <span class="truncate">Ada <strong>{{ pendingLeavesCount }}</strong> request cuti staf menanti review</span>
            </div>
          </div>
          <span class="flex items-center gap-1 text-[11px] font-bold bg-white/25 backdrop-blur-sm px-2.5 py-1 rounded-lg border border-white/30 whitespace-nowrap ml-2 shadow-xs">
            Lihat Data &rarr;
          </span>
        </router-link>
      </div>

      <!-- Main Page Content Body -->
      <main class="flex-1 max-w-7xl w-full mx-auto px-4 sm:px-6 lg:px-8 py-6 sm:py-8">
        <slot />
      </main>
    </div>
  </div>
</template>
