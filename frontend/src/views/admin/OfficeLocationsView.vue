<script setup>
import { nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import AdminLayout from '@/layouts/AdminLayout.vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const auth = useAuthStore()
const data = ref(null)
const loading = ref(true)
const error = ref('')
const success = ref('')
const gpsFeedback = ref('')
const mapEl = ref(null)
const mapLoadError = ref(false)
let leafletMap = null
let leafletMarker = null
let leafletCircle = null
let leafletLoadPromise = null
let updatingFromMap = false

function loadLeaflet() {
  if (typeof window !== 'undefined' && window.L) return Promise.resolve(window.L)
  if (leafletLoadPromise) return leafletLoadPromise
  leafletLoadPromise = new Promise((resolve, reject) => {
    if (!document.querySelector('link[data-leaflet-css]')) {
      const css = document.createElement('link')
      css.rel = 'stylesheet'
      css.href = 'https://unpkg.com/leaflet@1.9.4/dist/leaflet.css'
      css.crossOrigin = ''
      css.setAttribute('data-leaflet-css', '1')
      document.head.appendChild(css)
    }
    const existing = document.querySelector('script[data-leaflet-js]')
    if (existing) {
      existing.addEventListener('load', () => resolve(window.L))
      existing.addEventListener('error', reject)
      return
    }
    const script = document.createElement('script')
    script.src = 'https://unpkg.com/leaflet@1.9.4/dist/leaflet.js'
    script.crossOrigin = ''
    script.setAttribute('data-leaflet-js', '1')
    script.onload = () => resolve(window.L)
    script.onerror = reject
    document.head.appendChild(script)
  })
  return leafletLoadPromise
}

function getModalCoords() {
  const lat = Number.parseFloat(modal.value.latitude)
  const lng = Number.parseFloat(modal.value.longitude)
  const radius = Math.max(10, Number.parseFloat(modal.value.radius_meters) || 100)
  return {
    lat: Number.isNaN(lat) ? -8.65 : lat,
    lng: Number.isNaN(lng) ? 115.216667 : lng,
    radius,
  }
}

function syncMapFromInputs(centerMap = false) {
  if (!leafletMap || !leafletMarker || !leafletCircle) return
  const { lat, lng, radius } = getModalCoords()
  leafletMarker.setLatLng([lat, lng])
  leafletCircle.setLatLng([lat, lng])
  leafletCircle.setRadius(radius)
  if (centerMap) {
    leafletMap.setView([lat, lng], Math.max(leafletMap.getZoom(), 17))
  }
}

function destroyMap() {
  if (leafletMap) {
    leafletMap.remove()
    leafletMap = null
    leafletMarker = null
    leafletCircle = null
  }
}

async function initMap() {
  mapLoadError.value = false
  await nextTick()
  if (!mapEl.value || !modal.value.open) return
  try {
    const L = await loadLeaflet()
    if (!mapEl.value || !modal.value.open) return
    destroyMap()
    const init = getModalCoords()
    leafletMap = L.map(mapEl.value).setView([init.lat, init.lng], 17)

    const osmLayer = L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      maxZoom: 19,
      referrerPolicy: 'strict-origin-when-cross-origin',
      attribution: '&copy; OpenStreetMap',
    }).addTo(leafletMap)

    const satelliteLayer = L.tileLayer(
      'https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}',
      { maxZoom: 19, attribution: 'Tiles &copy; Esri' },
    )

    const streetLayer = L.tileLayer(
      'https://server.arcgisonline.com/ArcGIS/rest/services/World_Street_Map/MapServer/tile/{z}/{y}/{x}',
      { maxZoom: 19, attribution: 'Tiles &copy; Esri' },
    )

    L.control
      .layers({
        OpenStreetMap: osmLayer,
        Satelit: satelliteLayer,
        'Peta Jalan (Esri)': streetLayer,
      })
      .addTo(leafletMap)

    leafletMarker = L.marker([init.lat, init.lng], { draggable: true }).addTo(leafletMap)
    leafletCircle = L.circle([init.lat, init.lng], {
      color: '#10b981',
      fillColor: '#10b981',
      fillOpacity: 0.2,
      radius: init.radius,
    }).addTo(leafletMap)

    leafletMarker.on('dragend', (e) => {
      const pos = e.target.getLatLng()
      updatingFromMap = true
      modal.value.latitude = pos.lat.toFixed(7)
      modal.value.longitude = pos.lng.toFixed(7)
      syncMapFromInputs(false)
      nextTick(() => {
        updatingFromMap = false
      })
    })

    leafletMap.on('click', (e) => {
      updatingFromMap = true
      modal.value.latitude = e.latlng.lat.toFixed(7)
      modal.value.longitude = e.latlng.lng.toFixed(7)
      syncMapFromInputs(false)
      nextTick(() => {
        updatingFromMap = false
      })
    })

    setTimeout(() => leafletMap?.invalidateSize(), 120)
  } catch {
    mapLoadError.value = true
  }
}
const modal = ref({
  open: false,
  id: null,
  name: '',
  latitude: '-8.650000',
  longitude: '115.216667',
  radius_meters: 100,
  max_accuracy_meters: 150,
  is_active: true,
})

async function load() {
  error.value = ''
  try {
    const res = await apiRequest('/admin/office-locations', { token: auth.token })
    data.value = res.data
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

function openForm(loc = null) {
  gpsFeedback.value = ''
  modal.value = {
    open: true,
    id: loc?.id || null,
    name: loc?.name || '',
    latitude: loc?.latitude ?? '-8.650000',
    longitude: loc?.longitude ?? '115.216667',
    radius_meters: loc?.radius_meters ?? 100,
    max_accuracy_meters: loc?.max_accuracy_meters ?? 150,
    is_active: loc ? Boolean(loc.is_active) : true,
  }
}

function detectMyLocation() {
  if (!navigator.geolocation) {
    gpsFeedback.value = 'Browser tidak mendukung GPS.'
    return
  }
  gpsFeedback.value = 'Mengambil koordinat GPS...'
  navigator.geolocation.getCurrentPosition(
    (pos) => {
      modal.value.latitude = Number(pos.coords.latitude).toFixed(7)
      modal.value.longitude = Number(pos.coords.longitude).toFixed(7)
      syncMapFromInputs(true)
      gpsFeedback.value = `Berhasil mengambil koordinat (akurasi ±${Math.round(pos.coords.accuracy)} meter).`
    },
    (err) => {
      gpsFeedback.value = `Gagal mendeteksi lokasi: ${err.message}`
    },
    { enableHighAccuracy: true, timeout: 10000 },
  )
}

async function save() {
  error.value = ''
  success.value = ''
  try {
    const url = modal.value.id ? `/admin/office-locations/${modal.value.id}` : '/admin/office-locations'
    const method = modal.value.id ? 'PUT' : 'POST'
    const res = await apiRequest(url, {
      method,
      token: auth.token,
      body: {
        name: modal.value.name,
        latitude: Number(modal.value.latitude),
        longitude: Number(modal.value.longitude),
        radius_meters: Number(modal.value.radius_meters),
        max_accuracy_meters: modal.value.max_accuracy_meters !== '' && modal.value.max_accuracy_meters !== null
          ? Number(modal.value.max_accuracy_meters)
          : null,
        is_active: Boolean(modal.value.is_active),
      },
    })
    modal.value.open = false
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

async function remove(loc) {
  if (!window.confirm(`Hapus lokasi ${loc.name}?`)) return
  error.value = ''
  success.value = ''
  try {
    const res = await apiRequest(`/admin/office-locations/${loc.id}`, { method: 'DELETE', token: auth.token })
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

async function toggleMode(type) {
  const isWfh = type === 'wfh'
  const current = isWfh ? data.value?.is_wfh_mode : data.value?.is_local_mode
  const msg = isWfh
    ? (current
        ? 'Nonaktifkan Mode WFH dan kembalikan presensi staf ke validasi radius GPS kantor?'
        : 'Aktifkan Mode WFH? Validasi GPS akan dinonaktifkan dan presensi mengikuti jadwal kerja (±15 menit).')
    : (current
        ? 'Nonaktifkan Mode Local dan kembalikan presensi staf ke validasi radius GPS kantor?'
        : 'Aktifkan Mode Local? Presensi staf berjalan tanpa validasi GPS dan tanpa batasan waktu.')
  if (!window.confirm(msg)) return

  error.value = ''
  success.value = ''
  try {
    const endpoint = isWfh ? '/admin/office-locations/toggle-wfh' : '/admin/office-locations/toggle-local'
    const res = await apiRequest(endpoint, { method: 'POST', token: auth.token })
    success.value = res.message
    await load()
  } catch (err) {
    error.value = err.message
  }
}

watch(
  () => modal.value.open,
  (isOpen) => {
    if (isOpen) {
      initMap()
    } else {
      destroyMap()
    }
  },
)

watch(() => [modal.value.latitude, modal.value.longitude], () => {
  if (!updatingFromMap) syncMapFromInputs(true)
})
watch(() => modal.value.radius_meters, () => syncMapFromInputs(false))

onMounted(load)
onBeforeUnmount(destroyMap)
</script>

<template>
  <AdminLayout>
    <!-- Header Section -->
    <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4 mb-8">
      <div>
        <h1 class="text-2xl sm:text-3xl font-bold text-white mb-2">
          Lokasi Kantor (GPS)
        </h1>
        <p class="text-gray-400 text-sm sm:text-base">
          Atur titik koordinat kantor dan radius jangkauan (meter) yang diizinkan untuk presensi staf berbasis GPS.
        </p>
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
          Tambah Lokasi Kantor
        </button>
      </div>
    </div>

    <div v-if="success" class="mb-6 p-4 rounded-xl bg-emerald-500/10 border border-emerald-500/20 text-emerald-400 text-sm">
      {{ success }}
    </div>
    <div v-if="error" class="mb-6 p-4 rounded-xl bg-rose-500/10 border border-rose-500/20 text-rose-400 text-sm">
      {{ error }}
    </div>

    <!-- Attendance Mode Toggles Card (WFH & Local) -->
    <div v-if="data" class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl shadow-xl mb-6 overflow-hidden">
      <!-- Mode WFH Row -->
      <div class="p-5 sm:p-6">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div class="flex items-start gap-3.5">
            <div
              class="w-11 h-11 rounded-xl flex items-center justify-center shrink-0 border"
              :class="data.is_wfh_mode ? 'bg-amber-500/15 border-amber-500/30 text-amber-400' : 'bg-emerald-500/15 border-emerald-500/30 text-emerald-400'"
            >
              <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path v-if="data.is_wfh_mode" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M3 12l2-2m0 0l7-7 7 7M5 10v10a1 1 0 001 1h3m10-11l2 2m-2-2v10a1 1 0 01-1 1h-3m-6 0a1 1 0 001-1v-4a1 1 0 011-1h2a1 1 0 011 1v4a1 1 0 001 1m-6 0h6" />
                <path v-else stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
              </svg>
            </div>
            <div>
              <div class="flex items-center gap-2.5 flex-wrap">
                <h2 class="text-base font-bold text-white">Mode WFH (Work From Home)</h2>
                <span
                  v-if="data.is_wfh_mode"
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-amber-500/15 text-amber-400 border border-amber-500/30"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-amber-400 animate-pulse"></span>
                  AKTIF (Berbasis Jadwal)
                </span>
                <span
                  v-else-if="data.is_local_mode"
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-gray-500/10 text-gray-400 border border-gray-500/20"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-gray-400"></span>
                  NONAKTIF (Mode Local Aktif)
                </span>
                <span
                  v-else
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/15 text-emerald-400 border border-emerald-500/30"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
                  NONAKTIF (Mode GPS Kantor)
                </span>
              </div>
              <p class="text-xs text-gray-400 mt-1 leading-relaxed">
                <template v-if="data.is_wfh_mode">
                  Validasi GPS saat ini <strong>dimatikan</strong>. Staf dapat presensi dari mana saja selama jam operasional jadwal kerja (dibuka <strong>15 menit sebelum</strong> jam masuk dan ditutup <strong>15 menit setelah</strong> jam pulang).
                </template>
                <template v-else>
                  Jika diaktifkan, validasi radius GPS dinonaktifkan sementara dan presensi dibatasi berdasarkan jadwal kerja staf (15 menit sebelum jam masuk s/d 15 menit setelah jam pulang).
                </template>
              </p>
            </div>
          </div>

          <button
            type="button"
            class="shrink-0 inline-flex items-center gap-2.5 px-4 py-2.5 rounded-xl font-semibold text-xs sm:text-sm transition duration-200 cursor-pointer border"
            :class="data.is_wfh_mode ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-300' : 'bg-amber-500/15 border-amber-500/30 text-amber-300'"
            @click="toggleMode('wfh')"
          >
            <span
              class="relative inline-flex items-center w-9.5 h-5.5 rounded-full p-0.5 transition-colors"
              :style="{ background: data.is_wfh_mode ? '#f59e0b' : '#475569' }"
            >
              <span
                class="w-4.5 h-4.5 rounded-full bg-white transition-transform"
                :style="{ transform: data.is_wfh_mode ? 'translateX(16px)' : 'translateX(0px)' }"
              ></span>
            </span>
            <span>{{ data.is_wfh_mode ? 'Matikan Mode WFH' : 'Aktifkan Mode WFH' }}</span>
          </button>
        </div>
      </div>

      <!-- Mode Local Row -->
      <div class="p-5 sm:p-6 border-t border-white/10">
        <div class="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div class="flex items-start gap-3.5">
            <div
              class="w-11 h-11 rounded-xl flex items-center justify-center shrink-0 border"
              :class="data.is_local_mode ? 'bg-blue-500/10 border-blue-500/20 text-blue-400' : 'bg-emerald-500/15 border-emerald-500/30 text-emerald-400'"
            >
              <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path v-if="data.is_local_mode" stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 12h14M5 12a2 2 0 01-2-2V6a2 2 0 012-2h14a2 2 0 012 2v4a2 2 0 01-2 2M5 12a2 2 0 00-2 2v4a2 2 0 002 2h14a2 2 0 002-2v-4a2 2 0 00-2-2m-2-4h.01M17 16h.01" />
                <path v-else stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8v4l3 3m6-3a9 9 0 11-18 0 9 9 0 0118 0z" />
              </svg>
            </div>
            <div>
              <div class="flex items-center gap-2.5 flex-wrap">
                <h2 class="text-base font-bold text-white">Mode Local</h2>
                <span
                  v-if="data.is_local_mode"
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-blue-500/10 text-blue-400 border border-blue-500/20"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-sky-400 animate-pulse"></span>
                  AKTIF (Tanpa GPS &amp; Batas Waktu)
                </span>
                <span
                  v-else-if="data.is_wfh_mode"
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-gray-500/10 text-gray-400 border border-gray-500/20"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-gray-400"></span>
                  NONAKTIF (Mode WFH Aktif)
                </span>
                <span
                  v-else
                  class="inline-flex items-center gap-1.5 px-2.5 py-0.5 rounded-full text-xs font-semibold bg-emerald-500/15 text-emerald-400 border border-emerald-500/30"
                >
                  <span class="w-1.5 h-1.5 rounded-full bg-emerald-400"></span>
                  NONAKTIF (Mode GPS Kantor)
                </span>
              </div>
              <p class="text-xs text-gray-400 mt-1 leading-relaxed">
                <template v-if="data.is_local_mode">
                  Validasi GPS dan pembatasan waktu jadwal saat ini <strong>dimatikan</strong>. Staf dapat melakukan presensi dari mana saja dan kapan saja tanpa batas jam presensi.
                </template>
                <template v-else>
                  Jika diaktifkan, presensi tidak menggunakan GPS dan tidak ada batasan waktu jadwal (staf dapat melakukan presensi kapan saja).
                </template>
              </p>
            </div>
          </div>

          <button
            type="button"
            class="shrink-0 inline-flex items-center gap-2.5 px-4 py-2.5 rounded-xl font-semibold text-xs sm:text-sm transition duration-200 cursor-pointer border"
            :class="data.is_local_mode ? 'bg-emerald-500/15 border-emerald-500/30 text-emerald-300' : 'bg-blue-500/10 border-blue-500/20 text-blue-300'"
            @click="toggleMode('local')"
          >
            <span
              class="relative inline-flex items-center w-9.5 h-5.5 rounded-full p-0.5 transition-colors"
              :style="{ background: data.is_local_mode ? '#3b82f6' : '#475569' }"
            >
              <span
                class="w-4.5 h-4.5 rounded-full bg-white transition-transform"
                :style="{ transform: data.is_local_mode ? 'translateX(16px)' : 'translateX(0px)' }"
              ></span>
            </span>
            <span>{{ data.is_local_mode ? 'Matikan Mode Local' : 'Aktifkan Mode Local' }}</span>
          </button>
        </div>
      </div>
    </div>

    <!-- Table Card -->
    <div class="backdrop-blur-xl bg-white/5 border border-white/10 rounded-2xl overflow-hidden shadow-xl mb-6">
      <div class="overflow-x-auto">
        <table class="w-full text-left border-collapse whitespace-nowrap">
          <thead>
            <tr class="border-b border-white/10 bg-white/5 text-gray-300 text-xs uppercase font-semibold tracking-wider">
              <th class="px-6 py-4">Nama Lokasi</th>
              <th class="px-6 py-4">Koordinat (Lat, Lng)</th>
              <th class="px-6 py-4">Radius Maksimal</th>
              <th class="px-6 py-4">Batas Akurasi GPS</th>
              <th class="px-6 py-4">Status</th>
              <th class="px-6 py-4 text-right">Aksi</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-white/5 text-sm text-gray-300">
            <tr v-if="loading">
              <td colspan="6" class="px-6 py-12 text-center text-gray-500">Memuat lokasi kantor...</td>
            </tr>
            <tr v-for="loc in data?.locations" :key="loc.id" class="hover:bg-white/5 transition-all duration-200">
              <td class="px-6 py-4">
                <span class="font-semibold text-white">{{ loc.name }}</span>
              </td>
              <td class="px-6 py-4">
                <div class="flex items-center gap-2">
                  <span class="text-xs text-gray-300 font-mono">
                    {{ Number(loc.latitude).toFixed(6) }}, {{ Number(loc.longitude).toFixed(6) }}
                  </span>
                  <a
                    :href="`https://www.google.com/maps?q=${loc.latitude},${loc.longitude}`"
                    target="_blank"
                    rel="noopener noreferrer"
                    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-lg bg-blue-500/10 border border-blue-500/20 text-blue-400 hover:bg-blue-500/20 text-[11px] font-medium transition"
                  >
                    Maps
                  </a>
                </div>
              </td>
              <td class="px-6 py-4">
                <span class="inline-flex items-center px-2.5 py-1 rounded-lg text-xs font-semibold bg-emerald-500/10 text-emerald-400 border border-emerald-500/20">
                  {{ Number(loc.radius_meters).toLocaleString('id-ID') }} meter
                </span>
              </td>
              <td class="px-6 py-4 text-xs text-gray-400">
                {{ loc.max_accuracy_meters ? `${Number(loc.max_accuracy_meters).toLocaleString('id-ID')} meter` : 'Tidak dibatasi' }}
              </td>
              <td class="px-6 py-4">
                <span
                  v-if="loc.is_active"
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
                    class="p-2 rounded-lg bg-white/5 border border-white/10 text-gray-400 hover:text-white hover:bg-white/10 transition duration-200 cursor-pointer"
                    title="Edit"
                    @click="openForm(loc)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15.232 5.232l3.536 3.536m-2.036-5.036a2.5 2.5 0 113.536 3.536L6.5 21.036H3v-3.572L16.732 3.732z" />
                    </svg>
                  </button>
                  <button
                    type="button"
                    class="p-2 rounded-lg bg-rose-500/10 border border-rose-500/20 text-rose-400 hover:text-white hover:bg-rose-500 transition duration-200 cursor-pointer"
                    title="Hapus"
                    @click="remove(loc)"
                  >
                    <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                      <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M19 7l-.867 12.142A2 2 0 0116.138 21H7.862a2 2 0 01-1.995-1.858L5 7m5 4v6m4-6v6m1-10V4a1 1 0 00-1-1h-4a1 1 0 00-1 1v3M4 7h16" />
                    </svg>
                  </button>
                </div>
              </td>
            </tr>
            <tr v-if="!loading && !data?.locations?.length">
              <td colspan="6" class="px-6 py-12 text-center text-gray-500">
                Belum ada lokasi kantor terdaftar.
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- Modal Form -->
    <div v-if="modal.open" class="fixed inset-0 z-50 flex items-center justify-center p-4 bg-slate-950/60 backdrop-blur-md">
      <div class="w-full max-w-5xl max-h-[92vh] overflow-y-auto bg-slate-900 border border-white/10 rounded-2xl p-6 sm:p-8 shadow-2xl">
        <h3 class="text-xl font-bold text-white mb-1">
          {{ modal.id ? 'Edit Lokasi Kantor 📍' : 'Tambah Lokasi Kantor 📍' }}
        </h3>
        <p class="text-xs text-gray-400 mb-6">
          Atur titik koordinat, radius jangkauan, dan batas akurasi sinyal GPS.
        </p>

        <form class="grid grid-cols-1 lg:grid-cols-12 gap-6" @submit.prevent="save">
          <!-- Left Form Column -->
          <div class="lg:col-span-5 space-y-5">
            <div>
              <label class="block text-sm font-semibold text-gray-300 mb-2">
                Nama Lokasi Kantor <span class="text-rose-400">*</span>
              </label>
              <input
                v-model="modal.name"
                type="text"
                required
                placeholder="Misal: Kantor Pusat / Cabang Denpasar"
                class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 focus:outline-none focus:border-emerald-500 text-sm"
              />
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-semibold text-gray-300 mb-2">
                  Latitude <span class="text-rose-400">*</span>
                </label>
                <input
                  v-model="modal.latitude"
                  type="number"
                  step="any"
                  required
                  class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white font-mono text-sm focus:outline-none focus:border-emerald-500"
                />
              </div>
              <div>
                <label class="block text-sm font-semibold text-gray-300 mb-2">
                  Longitude <span class="text-rose-400">*</span>
                </label>
                <input
                  v-model="modal.longitude"
                  type="number"
                  step="any"
                  required
                  class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white font-mono text-sm focus:outline-none focus:border-emerald-500"
                />
              </div>
            </div>

            <div>
              <button
                type="button"
                class="w-full px-4 py-2.5 rounded-xl bg-blue-500/10 border border-blue-500/30 text-blue-400 hover:bg-blue-500/20 text-xs font-semibold flex items-center justify-center gap-2 transition cursor-pointer"
                @click="detectMyLocation"
              >
                <svg class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M17.657 16.657L13.414 20.9a1.998 1.998 0 01-2.827 0l-4.244-4.243a8 8 0 1111.314 0z" />
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M15 11a3 3 0 11-6 0 3 3 0 016 0z" />
                </svg>
                <span>Ambil Titik Lokasi Saya Saat Ini</span>
              </button>
              <p v-if="gpsFeedback" class="mt-1.5 text-[11px] text-gray-400">{{ gpsFeedback }}</p>
            </div>

            <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
              <div>
                <label class="block text-sm font-semibold text-gray-300 mb-2">
                  Radius (Meter) <span class="text-rose-400">*</span>
                </label>
                <input
                  v-model="modal.radius_meters"
                  type="number"
                  min="10"
                  max="50000"
                  required
                  class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white text-sm focus:outline-none focus:border-emerald-500"
                />
                <p class="mt-1 text-[11px] text-gray-500">Rekomendasi: 50 – 150 meter.</p>
              </div>
              <div>
                <label class="block text-sm font-semibold text-gray-300 mb-2">Maks. Akurasi GPS (Meter)</label>
                <input
                  v-model="modal.max_accuracy_meters"
                  type="number"
                  min="10"
                  max="10000"
                  placeholder="Kosongkan = bebas"
                  class="w-full px-4 py-3 rounded-xl bg-slate-900/50 border border-white/10 text-white placeholder-gray-500 text-sm focus:outline-none focus:border-emerald-500"
                />
                <p class="mt-1 text-[11px] text-gray-500">Tolak sinyal meleset &gt; batas (mis. 150m).</p>
              </div>
            </div>

            <div class="pt-1">
              <label class="inline-flex items-center gap-3 cursor-pointer select-none">
                <input
                  v-model="modal.is_active"
                  type="checkbox"
                  class="w-4 h-4 rounded border-white/20 bg-slate-900 text-emerald-500 focus:ring-emerald-500"
                />
                <span class="text-sm font-medium text-gray-200">Aktifkan lokasi kantor ini untuk presensi</span>
              </label>
            </div>

            <div class="flex items-center gap-3 pt-2">
              <button
                type="submit"
                class="px-5 py-3 rounded-xl bg-linear-to-r from-emerald-500 to-teal-600 text-white font-semibold text-sm shadow-lg shadow-emerald-500/20 hover:from-emerald-400 hover:to-teal-500 transition duration-300 cursor-pointer"
              >
                {{ modal.id ? 'Perbarui Lokasi' : 'Simpan Lokasi' }}
              </button>
              <button
                type="button"
                class="px-5 py-3 rounded-xl bg-white/5 border border-white/10 text-gray-300 font-semibold text-sm hover:bg-white/10 hover:text-white transition duration-300 cursor-pointer"
                @click="modal.open = false"
              >
                Batal
              </button>
            </div>
          </div>

          <!-- Right Interactive Map Column -->
          <div class="lg:col-span-7 flex flex-col">
            <div class="flex items-center justify-between mb-2">
              <span class="text-sm font-semibold text-gray-300">Peta Interaktif &amp; Pratinjau Radius</span>
              <span class="text-[11px] text-gray-400">Klik peta atau geser pin untuk mengatur titik kantor</span>
            </div>
            <div
              v-if="mapLoadError"
              class="w-full rounded-2xl border border-white/10 bg-slate-900/80 flex items-center justify-center text-xs text-gray-400 p-6 text-center"
              style="height: 380px;"
            >
              Peta interaktif tidak dapat dimuat (butuh koneksi internet). Anda tetap dapat mengisi Latitude &amp; Longitude secara manual atau memakai tombol Ambil Titik Lokasi Saya.
            </div>
            <div
              v-else
              ref="mapEl"
              class="w-full rounded-2xl border border-white/10 overflow-hidden bg-slate-900/80"
              style="height: 380px;"
            ></div>
            <p class="mt-2 text-[11px] text-gray-500">
              Tips: Anda juga dapat menyalin koordinat langsung dari Google Maps (klik kanan pada titik di Google Maps) lalu tempel ke kolom Latitude &amp; Longitude.
            </p>
          </div>
        </form>
      </div>
    </div>
  </AdminLayout>
</template>
