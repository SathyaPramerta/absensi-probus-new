<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import Chart from 'chart.js/auto'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { getDeptColor } from '@/utils/deptColors'

const auth = useAuthStore()
const data = ref(null)
const loading = ref(true)
const error = ref('')

const filters = ref({
  start_date: '',
  end_date: '',
  top_start_date: '',
  top_end_date: '',
})

const dailyCanvas = ref(null)
const kpiCanvas = ref(null)
let dailyChart = null
let kpiChart = null

function destroyCharts() {
  if (dailyChart) {
    dailyChart.destroy()
    dailyChart = null
  }
  if (kpiChart) {
    kpiChart.destroy()
    kpiChart = null
  }
}

function renderCharts() {
  destroyCharts()
  if (!data.value) return

  if (dailyCanvas.value) {
    dailyChart = new Chart(dailyCanvas.value.getContext('2d'), {
      type: 'bar',
      data: {
        labels: data.value.chart_labels,
        datasets: [
          {
            label: 'Tepat Waktu',
            data: data.value.on_time_data,
            backgroundColor: '#38bdf8',
            borderColor: '#38bdf8',
            borderWidth: 1,
            borderRadius: 6,
            borderSkipped: false,
          },
          {
            label: 'Terlambat',
            data: data.value.late_data,
            backgroundColor: '#f97316',
            borderColor: '#f97316',
            borderWidth: 1,
            borderRadius: 6,
            borderSkipped: false,
          },
          {
            label: 'Alpa',
            data: data.value.absent_data,
            backgroundColor: 'rgba(254, 226, 226, 0.25)',
            borderColor: 'rgba(254, 226, 226, 0.6)',
            borderWidth: 1,
            borderRadius: 6,
            borderSkipped: false,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: {
            position: 'top',
            align: 'start',
            labels: {
              color: '#94a3b8',
              padding: 20,
              font: { size: 12, weight: '500' },
              usePointStyle: true,
              pointStyle: 'circle',
            },
          },
          tooltip: {
            backgroundColor: 'rgba(15, 23, 42, 0.9)',
            titleColor: '#fff',
            bodyColor: '#cbd5e1',
            borderColor: 'rgba(255, 255, 255, 0.1)',
            borderWidth: 1,
            padding: 10,
            displayColors: true,
            callbacks: {
              label(context) {
                return ` ${context.dataset.label}: ${context.raw}%`
              },
            },
          },
        },
        scales: {
          x: {
            stacked: true,
            grid: { display: false },
            ticks: { color: '#94a3b8', font: { size: 11 } },
          },
          y: {
            stacked: true,
            min: 0,
            max: 100,
            grid: { color: 'rgba(255, 255, 255, 0.05)' },
            ticks: {
              color: '#94a3b8',
              font: { size: 11 },
              callback(value) {
                return `${value}%`
              },
            },
          },
        },
      },
    })
  }

  if (kpiCanvas.value) {
    const lineCtx = kpiCanvas.value.getContext('2d')
    const grad = lineCtx.createLinearGradient(0, 0, 0, 180)
    grad.addColorStop(0, 'rgba(249, 115, 22, 0.25)')
    grad.addColorStop(1, 'rgba(249, 115, 22, 0)')

    kpiChart = new Chart(lineCtx, {
      type: 'line',
      data: {
        labels: data.value.month_labels,
        datasets: [
          {
            label: 'Rata-Rata KPI',
            data: data.value.monthly_kpis,
            borderColor: '#f97316',
            backgroundColor: grad,
            borderWidth: 2.5,
            fill: true,
            tension: 0.4,
            pointRadius: 0,
            pointHoverRadius: 6,
            pointHoverBackgroundColor: '#f97316',
            pointHoverBorderColor: '#fff',
            pointHoverBorderWidth: 1.5,
          },
        ],
      },
      options: {
        responsive: true,
        maintainAspectRatio: false,
        plugins: {
          legend: { display: false },
          tooltip: {
            backgroundColor: 'rgba(15, 23, 42, 0.9)',
            titleColor: '#fff',
            bodyColor: '#cbd5e1',
            borderColor: 'rgba(255, 255, 255, 0.1)',
            borderWidth: 1,
            padding: 8,
            callbacks: {
              label(context) {
                return ` KPI: ${context.raw !== null ? `${Number(context.raw).toFixed(2)}%` : '-'}`
              },
            },
          },
        },
        scales: {
          x: {
            grid: { display: false },
            ticks: { color: '#94a3b8', font: { size: 10 } },
          },
          y: {
            min: 0,
            max: 100,
            grid: { color: 'rgba(255, 255, 255, 0.03)' },
            ticks: {
              color: '#64748b',
              font: { size: 9 },
              callback(value) {
                return `${value}%`
              },
            },
          },
        },
      },
    })
  }
}

async function load() {
  error.value = ''
  try {
    const q = new URLSearchParams()
    if (filters.value.start_date) q.set('start_date', filters.value.start_date)
    if (filters.value.end_date) q.set('end_date', filters.value.end_date)
    if (filters.value.top_start_date) q.set('top_start_date', filters.value.top_start_date)
    if (filters.value.top_end_date) q.set('top_end_date', filters.value.top_end_date)

    const res = await apiRequest(`/admin/dashboard?${q.toString()}`, { token: auth.token })
    data.value = res.data
    filters.value.start_date = res.data.start_date
    filters.value.end_date = res.data.end_date
    filters.value.top_start_date = res.data.top_start_date
    filters.value.top_end_date = res.data.top_end_date

    loading.value = false
    await nextTick()
    renderCharts()
  } catch (err) {
    error.value = err.message || 'Gagal memuat dashboard.'
    loading.value = false
  }
}

function rankCardStyle(rank) {
  if (rank === 1) return 'bg-amber-500/10 text-amber-400 border border-amber-500/30 shadow-[0_0_10px_rgba(245,158,11,0.15)]'
  if (rank === 2) return 'bg-slate-300/10 text-slate-300 border border-slate-300/30'
  if (rank === 3) return 'bg-amber-700/10 text-amber-600 border border-amber-700/30'
  return 'bg-white/5 border border-white/5 text-gray-400'
}

onMounted(load)
onBeforeUnmount(destroyCharts)
</script>

<template>
  <AdminLayout>
    <!-- Welcome Section -->
    <div class="mb-8 sm:mb-10">
      <h1 class="text-2xl sm:text-3xl font-bold text-white mb-2">
        Dashboard Admin 🛡️
      </h1>
      <p class="text-gray-400 text-sm sm:text-base">
        Selamat datang, {{ auth.user?.name || 'Administrator' }}. Kelola data absensi staff dari sini.
      </p>
    </div>

    <div v-if="error" class="mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm">
      {{ error }}
    </div>

    <!-- Stats Cards (Identity) -->
    <div class="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-4 sm:gap-6">
      <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 sm:p-6 hover:bg-white/10 transition-all duration-300">
        <div class="flex items-center gap-4">
          <div class="w-12 h-12 rounded-xl bg-linear-to-br from-emerald-500 to-teal-600 flex items-center justify-center shadow-lg shadow-emerald-500/20 shrink-0">
            <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z" />
            </svg>
          </div>
          <div>
            <p class="text-xs sm:text-sm text-gray-400">Login sebagai</p>
            <p class="text-base sm:text-lg font-semibold text-white">{{ auth.user?.name || '-' }}</p>
          </div>
        </div>
      </div>

      <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 sm:p-6 hover:bg-white/10 transition-all duration-300">
        <div class="flex items-center gap-4">
          <div class="w-12 h-12 rounded-xl bg-linear-to-br from-cyan-500 to-blue-600 flex items-center justify-center shadow-lg shadow-cyan-500/20 shrink-0">
            <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 8l7.89 5.26a2 2 0 002.22 0L21 8M5 19h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
            </svg>
          </div>
          <div class="min-w-0">
            <p class="text-xs sm:text-sm text-gray-400">Email</p>
            <p class="text-base sm:text-lg font-semibold text-white break-all">{{ auth.user?.email || '-' }}</p>
          </div>
        </div>
      </div>

      <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 sm:p-6 hover:bg-white/10 transition-all duration-300 sm:col-span-2 lg:col-span-1">
        <div class="flex items-center gap-4">
          <div class="w-12 h-12 rounded-xl bg-linear-to-br from-amber-500 to-orange-600 flex items-center justify-center shadow-lg shadow-amber-500/20 shrink-0">
            <svg class="w-6 h-6 text-white" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4.354a4 4 0 110 5.292M15 21H3v-1a6 6 0 0112 0v1zm0 0h6v-1a6 6 0 00-9-5.197M13 7a4 4 0 11-8 0 4 4 0 018 0z" />
            </svg>
          </div>
          <div>
            <p class="text-xs sm:text-sm text-gray-400">Role</p>
            <p class="text-base sm:text-lg font-semibold text-amber-400">Administrator</p>
          </div>
        </div>
      </div>
    </div>

    <div v-if="loading" class="mt-8 backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-10 text-center text-sm text-gray-400">
      Memuat analitik...
    </div>

    <template v-else-if="data">
      <!-- Charts Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mt-8 sm:mt-10">
        <div class="lg:col-span-2 backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 sm:p-6 flex flex-col justify-between">
          <div>
            <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-6">
              <div>
                <h2 class="text-lg font-semibold text-white">Ringkasan Presensi 📊</h2>
                <p class="text-xs text-gray-400">Ringkasan persentase kehadiran tepat waktu, keterlambatan, dan mangkir staff</p>
              </div>
              <form class="flex flex-wrap items-center gap-2" @submit.prevent="load">
                <input
                  v-model="filters.start_date"
                  type="date"
                  required
                  class="bg-white/5 border border-white/10 rounded-xl px-3 py-1.5 text-xs text-white focus:outline-none focus:ring-1 focus:ring-emerald-500 scheme-dark"
                />
                <span class="text-gray-400 text-xs">s/d</span>
                <input
                  v-model="filters.end_date"
                  type="date"
                  required
                  class="bg-white/5 border border-white/10 rounded-xl px-3 py-1.5 text-xs text-white focus:outline-none focus:ring-1 focus:ring-emerald-500 scheme-dark"
                />
                <button
                  type="submit"
                  class="bg-emerald-600 hover:bg-emerald-500 text-white text-xs font-semibold px-4 py-1.5 rounded-xl transition-all duration-300 shadow-lg shadow-emerald-600/20 cursor-pointer"
                >
                  Filter
                </button>
              </form>
            </div>
            <div class="h-80 w-full relative">
              <canvas ref="dailyCanvas" />
            </div>
          </div>
        </div>

        <!-- Average Team KPI -->
        <div class="lg:col-span-1 backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 sm:p-6 flex flex-col justify-between">
          <div>
            <div class="flex items-center justify-between">
              <h2 class="text-lg font-semibold text-white">Rata-Rata KPI Tim 📈</h2>
              <span class="text-xs text-gray-400 border border-white/10 bg-white/5 px-2.5 py-1 rounded-xl">Bulanan</span>
            </div>
            <p class="text-xs text-gray-400 mt-1">Skor kedisiplinan dan ketepatan waktu rata-rata seluruh tim</p>
          </div>

          <div class="my-4">
            <div class="flex items-baseline gap-2">
              <span class="text-4xl font-extrabold text-white tracking-tight">{{ Number(data.current_month_kpi).toFixed(2) }}%</span>
              <span
                v-if="data.kpi_change >= 0"
                class="inline-flex items-center px-2.5 py-0.5 rounded-lg text-xs font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20"
              >
                +{{ Math.abs(data.kpi_change).toFixed(2) }}%
              </span>
              <span
                v-else
                class="inline-flex items-center px-2.5 py-0.5 rounded-lg text-xs font-semibold bg-rose-500/10 text-rose-400 border border-rose-500/20"
              >
                -{{ Math.abs(data.kpi_change).toFixed(2) }}%
              </span>
            </div>
            <p class="text-xs text-gray-500 mt-1.5">Bulan lalu: {{ Number(data.last_month_kpi).toFixed(2) }}%</p>
          </div>

          <div class="h-56 w-full relative mt-2">
            <canvas ref="kpiCanvas" />
          </div>
        </div>
      </div>

      <!-- Attendance Today & Staff Performance Grid -->
      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6 mt-8 sm:mt-10 items-stretch">
        <!-- Left Side: Attendance Today -->
        <div class="lg:col-span-2 flex flex-col">
          <div class="mb-4 shrink-0">
            <h2 class="text-xl font-bold text-white mb-1">Presensi Hari Ini 📅</h2>
            <p class="text-gray-400 text-sm">Ringkasan real-time kehadiran dan ketidakhadiran staff hari ini.</p>
          </div>

          <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl overflow-hidden shadow-xl">
            <div class="overflow-x-auto">
              <table class="w-full text-left border-collapse whitespace-nowrap">
                <thead>
                  <tr class="border-b border-white/10 bg-white/5 text-gray-300 text-xs uppercase font-semibold tracking-wider">
                    <th class="px-3.5 py-3.5 text-center w-12">No</th>
                    <th class="px-4 py-3.5">Nama Staff</th>
                    <th class="px-4 py-3.5">Departemen</th>
                    <th class="px-4 py-3.5 text-center">Masuk / Keluar</th>
                    <th class="px-4 py-3.5 text-center">Status</th>
                  </tr>
                </thead>
                <tbody class="divide-y divide-white/5 text-sm text-gray-300">
                  <tr v-for="(att, i) in data.attendance_today" :key="i" class="hover:bg-white/5 transition-all duration-200">
                    <td class="px-3.5 py-3.5 text-center text-gray-400 font-mono w-12">{{ i + 1 }}</td>
                    <td class="px-4 py-3.5">
                      <div class="font-semibold text-white">{{ att.name }}</div>
                    </td>
                    <td class="px-4 py-3.5">
                      <span class="inline-flex items-center px-2.5 py-1 rounded-lg text-xs font-semibold border" :class="getDeptColor(att.department)">
                        {{ att.department }}
                      </span>
                    </td>
                    <td class="px-4 py-3.5 text-center font-mono">
                      <div class="inline-flex items-center justify-center gap-1.5 text-xs">
                        <span :class="att.check_in !== '-' ? 'text-emerald-400 font-semibold' : 'text-gray-500'">{{ att.check_in }}</span>
                        <span class="text-gray-600 text-[11px]">/</span>
                        <span :class="att.check_out !== '-' ? 'text-blue-400 font-semibold' : 'text-gray-500'">{{ att.check_out }}</span>
                      </div>
                    </td>
                    <td class="px-4 py-3.5 text-center">
                      <span v-if="att.status === 'Present'" class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                        <span class="w-1.5 h-1.5 rounded-full bg-emerald-400 mr-1.5"></span>Hadir
                      </span>
                      <span v-else-if="att.status === 'Sakit'" class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-amber-500/10 text-amber-400 border border-amber-500/20">
                        <span class="w-1.5 h-1.5 rounded-full bg-amber-400 mr-1.5"></span>Sakit
                      </span>
                      <span v-else-if="att.status === 'Izin'" class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-purple-500/10 text-purple-400 border border-purple-500/20">
                        <span class="w-1.5 h-1.5 rounded-full bg-purple-400 mr-1.5"></span>Izin
                      </span>
                      <span v-else-if="att.status === 'Cuti'" class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-cyan-500/10 text-cyan-400 border border-cyan-500/20">
                        <span class="w-1.5 h-1.5 rounded-full bg-cyan-400 mr-1.5"></span>Cuti
                      </span>
                      <span v-else-if="att.status === 'Public Holiday'" class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-sky-500/10 text-sky-400 border border-sky-500/20">
                        <span class="w-1.5 h-1.5 rounded-full bg-sky-400 mr-1.5"></span>Hari Libur
                      </span>
                      <span v-else-if="att.status === 'Tukar PH'" class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-indigo-500/10 text-indigo-400 border border-indigo-500/20">
                        <span class="w-1.5 h-1.5 rounded-full bg-indigo-400 mr-1.5"></span>Tukar PH
                      </span>
                      <span v-else-if="att.status === 'On Duty'" class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-blue-500/10 text-blue-400 border border-blue-500/20">
                        <span class="w-1.5 h-1.5 rounded-full bg-blue-400 mr-1.5"></span>Dinas Luar
                      </span>
                      <span v-else class="inline-flex items-center px-2.5 py-1 rounded-full text-xs font-semibold bg-rose-500/10 text-rose-400 border border-rose-500/20">
                        <span class="w-1.5 h-1.5 rounded-full bg-rose-400 mr-1.5"></span>Alpa
                      </span>
                    </td>
                  </tr>
                  <tr v-if="!data.attendance_today?.length">
                    <td colspan="5" class="px-6 py-12 text-center text-gray-500">
                      Tidak ada data staff untuk hari ini.
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>

        <!-- Right Side: Staff Performance -->
        <div class="lg:col-span-1 flex flex-col lg:h-0 lg:min-h-full">
          <div class="mb-4 shrink-0">
            <h2 class="text-xl font-bold text-white mb-1">Performa Staff 🏆</h2>
            <p class="text-gray-400 text-sm">Peringkat staff berdasarkan persentase kehadiran.</p>
          </div>

          <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 sm:p-6 flex flex-col flex-1 min-h-0 shadow-xl">
            <div class="flex items-center justify-between border-b border-white/10 pb-4 mb-4 shrink-0 gap-2">
              <span class="text-xs text-gray-400 font-semibold">Rentang Tanggal:</span>
              <form class="flex items-center gap-1.5" @submit.prevent="load">
                <input
                  v-model="filters.top_start_date"
                  type="date"
                  required
                  class="bg-white/5 border border-white/10 rounded-xl px-2 py-1 text-[10px] text-white focus:outline-none focus:ring-1 focus:ring-emerald-500 scheme-dark"
                  @change="load"
                />
                <span class="text-gray-400 text-[10px]">s/d</span>
                <input
                  v-model="filters.top_end_date"
                  type="date"
                  required
                  class="bg-white/5 border border-white/10 rounded-xl px-2 py-1 text-[10px] text-white focus:outline-none focus:ring-1 focus:ring-emerald-500 scheme-dark"
                  @change="load"
                />
              </form>
            </div>

            <div class="space-y-3 overflow-y-auto pr-1 flex-1 min-h-0 custom-scrollbar">
              <div
                v-for="(staff, idx) in data.top_staff"
                :key="staff.user_id"
                :class="['p-2.5 rounded-xl transition duration-300 hover:bg-white/10', rankCardStyle(idx + 1)]"
              >
                <div class="flex items-center justify-between gap-2">
                  <div class="flex items-center gap-2.5 min-w-0 flex-1">
                    <span v-if="idx === 0" class="text-2xl select-none shrink-0">🥇</span>
                    <span v-else-if="idx === 1" class="text-2xl select-none shrink-0">🥈</span>
                    <span v-else-if="idx === 2" class="text-2xl select-none shrink-0">🥉</span>
                    <span v-else class="w-7 h-7 rounded-lg bg-slate-900 border border-white/10 flex items-center justify-center text-xs font-mono font-bold shrink-0">
                      #{{ idx + 1 }}
                    </span>

                    <div class="min-w-0 flex-1">
                      <div class="flex items-center gap-1.5 flex-wrap">
                        <span class="text-xs font-bold text-white leading-snug">{{ staff.name }}</span>
                        <span class="inline-block px-1.5 py-0.5 rounded text-[9px] font-semibold border leading-tight shrink-0" :class="getDeptColor(staff.department)">
                          {{ staff.department }}
                        </span>
                      </div>
                    </div>
                  </div>
                  <div class="shrink-0 ml-1">
                    <span
                      :class="[
                        'inline-flex items-center px-2 py-0.5 rounded-md text-[10px] font-extrabold border',
                        staff.on_time_rate >= 80
                          ? 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'
                          : staff.on_time_rate >= 50
                            ? 'bg-amber-500/10 text-amber-400 border-amber-500/20'
                            : 'bg-rose-500/10 text-rose-400 border-rose-500/20',
                      ]"
                    >
                      {{ staff.on_time_rate }}%
                    </span>
                  </div>
                </div>
                <div class="mt-1.5 pl-9 flex flex-wrap items-center gap-x-1.5 gap-y-0.5 text-[9px] text-gray-400 font-semibold">
                  <span>{{ staff.total_present }} Masuk</span>
                  <span v-if="staff.approved_leave_count > 0" class="text-purple-400">({{ staff.approved_leave_count }} Izin/Cuti)</span>
                  <span class="text-gray-600">•</span>
                  <span :class="staff.total_late_seconds > 0 ? 'text-amber-400' : 'text-gray-400'">Telat: {{ staff.total_late_text }}</span>
                  <span class="text-gray-600">•</span>
                  <span class="text-emerald-400">Awal: {{ staff.total_early_text }}</span>
                </div>
              </div>

              <div v-if="!data.top_staff?.length" class="text-center py-12 text-gray-500 text-xs italic">
                Belum ada data presensi.
              </div>
            </div>

            <div class="text-[10px] text-gray-500 text-center italic mt-4 border-t border-white/5 pt-3 select-none shrink-0">
              Diurutkan berdasarkan Ketepatan Waktu, Menit Telat, Kedatangan Awal &amp; Kehadiran
            </div>
          </div>
        </div>
      </div>

      <!-- Info Section -->
      <div class="mt-8 sm:mt-10 backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl p-5 sm:p-6">
        <div class="flex items-center gap-3 mb-4">
          <svg class="w-5 h-5 text-emerald-400" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z" />
          </svg>
          <h2 class="text-lg font-semibold text-white">Informasi</h2>
        </div>
        <p class="text-gray-400 text-sm leading-relaxed">
          Anda berhasil masuk ke panel administrator. Dari sini Anda dapat mengelola data departemen,
          memantau rekap absensi, dan mengatur konfigurasi sistem lainnya melalui menu navigasi di atas.
        </p>
      </div>
    </template>
  </AdminLayout>
</template>

<style scoped>
.custom-scrollbar::-webkit-scrollbar {
  width: 4px;
}
.custom-scrollbar::-webkit-scrollbar-track {
  background: rgba(255, 255, 255, 0.02);
  border-radius: 9999px;
}
.custom-scrollbar::-webkit-scrollbar-thumb {
  background: rgba(255, 255, 255, 0.15);
  border-radius: 9999px;
}
.custom-scrollbar::-webkit-scrollbar-thumb:hover {
  background: rgba(255, 255, 255, 0.28);
}
</style>
