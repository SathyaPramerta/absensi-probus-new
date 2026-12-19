<script setup>
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { apiRequest } from '@/services/api'
import { useAuthStore } from '@/stores/auth'

const props = defineProps({
  open: { type: Boolean, default: false },
  userId: { type: [Number, String], default: null },
  staffName: { type: String, default: 'Staf Terpilih' },
  prefillDate: { type: String, default: '' },
  endpoint: { type: String, default: '/supervisor/leaves/verify-attendance' },
})

const emit = defineEmits(['close'])
const auth = useAuthStore()

const checkDate = ref('')
const loading = ref(false)
const errorMessage = ref('')
const result = ref(null)

watch(
  () => [props.open, props.userId, props.prefillDate],
  ([isOpen]) => {
    if (!isOpen) return
    errorMessage.value = ''
    result.value = null
    if (props.prefillDate && props.prefillDate.trim()) {
      checkDate.value = props.prefillDate.trim()
      executeCheck()
    } else {
      const yesterday = new Date()
      yesterday.setDate(yesterday.getDate() - 1)
      checkDate.value = yesterday.toISOString().slice(0, 10)
    }
  },
)

async function executeCheck() {
  if (!props.userId || !checkDate.value) {
    errorMessage.value = 'Silakan pilih tanggal yang ingin diperiksa.'
    return
  }
  loading.value = true
  errorMessage.value = ''
  result.value = null
  try {
    const res = await apiRequest(
      `${props.endpoint}?user_id=${encodeURIComponent(props.userId)}&date=${encodeURIComponent(checkDate.value)}`,
      { token: auth.token },
    )
    result.value = res.data
  } catch (err) {
    errorMessage.value = err.message || 'Gagal memeriksa presensi staf.'
  } finally {
    loading.value = false
  }
}

function handleKeydown(e) {
  if (e.key === 'Escape' && props.open) {
    emit('close')
  }
}

onMounted(() => document.addEventListener('keydown', handleKeydown))
onBeforeUnmount(() => document.removeEventListener('keydown', handleKeydown))
</script>

<template>
  <div
    v-if="open"
    class="fixed inset-0 z-50 overflow-y-auto bg-slate-950/75 backdrop-blur-md p-3 sm:p-6 transition-all duration-200"
    @click.self="emit('close')"
  >
    <div class="min-h-full flex items-center justify-center p-2 sm:p-4" @click.self="emit('close')">
      <div class="bg-white rounded-3xl max-w-2xl w-full shadow-2xl border border-gray-200 overflow-hidden flex flex-col max-h-[92vh] text-gray-800">
        <!-- Modal Header -->
        <div class="px-5 py-4 sm:px-6 sm:py-5 bg-linear-to-r from-indigo-600 via-indigo-700 to-blue-700 text-white flex items-center justify-between gap-3 shrink-0">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-10 h-10 rounded-2xl bg-white/15 border border-white/20 text-white flex items-center justify-center text-lg shrink-0 shadow-inner">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
              </svg>
            </div>
            <div class="min-w-0">
              <h3 class="text-base sm:text-lg font-bold text-white tracking-tight">Verifikasi Presensi Tukar Off</h3>
              <p class="text-xs text-indigo-100 mt-0.5 truncate">
                Periksa apakah staf benar-benar hadir fisik masuk kantor pada tanggal yang diklaim.
              </p>
            </div>
          </div>

          <button
            type="button"
            class="w-9 h-9 rounded-xl bg-white/10 hover:bg-white/20 text-white/80 hover:text-white flex items-center justify-center transition border border-white/10 shrink-0 cursor-pointer"
            title="Tutup (ESC)"
            @click="emit('close')"
          >
            <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
            </svg>
          </button>
        </div>

        <!-- Modal Body -->
        <div class="p-5 sm:p-6 overflow-y-auto space-y-5">
          <div class="p-4 rounded-2xl bg-slate-50 border border-slate-200/80 space-y-4">
            <div class="grid grid-cols-1 sm:grid-cols-2 gap-3.5">
              <div>
                <label class="block text-xs font-semibold text-gray-700 mb-1">Staf yang Mengajukan</label>
                <div class="w-full px-3.5 py-2.5 rounded-xl bg-white border border-gray-300 text-xs font-bold text-gray-800 shadow-xs truncate">
                  {{ staffName || 'Staf Terpilih' }}
                </div>
              </div>

              <div>
                <label class="block text-xs font-semibold text-gray-700 mb-1">
                  Tanggal Masuk yang Diklaim <span class="text-rose-500">*</span>
                </label>
                <input
                  v-model="checkDate"
                  type="date"
                  required
                  class="w-full px-3.5 py-2 rounded-xl bg-white border border-gray-300 text-xs font-medium text-gray-800 focus:ring-2 focus:ring-indigo-500 focus:outline-none shadow-xs"
                />
              </div>
            </div>

            <div class="flex items-center justify-between gap-3 pt-1">
              <span class="text-[11px] text-gray-500 italic">Masukkan tanggal saat staf masuk/jaga operasional.</span>
              <button
                type="button"
                :disabled="loading"
                class="px-4 py-2 rounded-xl bg-indigo-600 hover:bg-indigo-700 text-white text-xs font-semibold shadow-md shadow-indigo-500/20 transition flex items-center gap-1.5 cursor-pointer whitespace-nowrap disabled:opacity-60"
                @click="executeCheck"
              >
                <svg class="w-3.5 h-3.5 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                  <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M21 21l-6-6m2-5a7 7 0 11-14 0 7 7 0 0114 0z" />
                </svg>
                Periksa Kehadiran
              </button>
            </div>
          </div>

          <div v-if="loading" class="text-center py-8">
            <div class="inline-flex items-center gap-2.5 px-4 py-2 rounded-xl bg-indigo-50 border border-indigo-100 text-indigo-700 text-xs font-semibold">
              <svg class="animate-spin w-4 h-4 text-indigo-600" fill="none" viewBox="0 0 24 24">
                <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
                <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z" />
              </svg>
              <span>Mengecek data presensi staf di sistem...</span>
            </div>
          </div>

          <div v-else-if="errorMessage" class="p-4 rounded-xl bg-rose-50 border border-rose-200 text-rose-700 text-xs font-medium">
            {{ errorMessage }}
          </div>

          <div v-else-if="result" class="space-y-4">
            <div
              :class="[
                'p-4 rounded-2xl border flex items-start gap-3',
                result.is_physical_present
                  ? 'bg-emerald-50 border-emerald-200 text-emerald-900'
                  : result.raw_records_count > 0
                    ? 'bg-amber-50 border-amber-200 text-amber-900'
                    : 'bg-rose-50 border-rose-200 text-rose-900',
              ]"
            >
              <div class="min-w-0 flex-1">
                <div class="text-sm font-bold tracking-tight">
                  <template v-if="result.is_physical_present">
                    Terverifikasi Hadir ({{ result.total_taps }}x tap presensi)
                  </template>
                  <template v-else-if="result.raw_records_count > 0">
                    Tercatat Izin / Ketidakhadiran
                  </template>
                  <template v-else>
                    Tidak Ada Presensi Fisik
                  </template>
                </div>
                <div class="text-xs mt-1 leading-relaxed">
                  {{ result.staff?.name }} · {{ result.formatted_date }}
                </div>
              </div>
            </div>

            <div class="grid grid-cols-2 sm:grid-cols-4 gap-3 text-xs">
              <div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
                <span class="text-[10px] uppercase font-bold text-gray-400 block mb-1">Hari &amp; Tanggal</span>
                <div class="font-bold text-gray-800">{{ result.formatted_date }}</div>
              </div>
              <div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
                <span class="text-[10px] uppercase font-bold text-gray-400 block mb-1">Presensi Masuk</span>
                <div class="font-bold text-emerald-600">{{ result.first_in ? `${result.first_in} WITA` : '-' }}</div>
              </div>
              <div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
                <span class="text-[10px] uppercase font-bold text-gray-400 block mb-1">Presensi Pulang</span>
                <div class="font-bold text-blue-600">{{ result.last_out ? `${result.last_out} WITA` : '-' }}</div>
              </div>
              <div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80">
                <span class="text-[10px] uppercase font-bold text-gray-400 block mb-1">Status Hari</span>
                <div class="font-bold text-gray-700">
                  {{ result.is_holiday ? `PH: ${result.holiday_name}` : result.is_weekend ? 'Akhir Pekan' : 'Hari Kerja' }}
                </div>
              </div>
            </div>

            <div class="p-3 rounded-xl bg-slate-50 border border-slate-200/80 text-[11px] text-gray-600 space-y-1">
              <div>
                <span class="font-semibold text-gray-700">Lokasi / Perangkat:</span>
                <span class="text-gray-800 ml-1">{{ result.location || result.device || '-' }}</span>
              </div>
              <div v-if="result.notes?.length">
                <span class="font-semibold text-gray-700">Catatan Absensi:</span>
                <span class="text-amber-800 font-medium ml-1">{{ result.notes.join('; ') }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Modal Footer -->
        <div class="px-5 py-3 sm:px-6 bg-slate-50 border-t border-slate-200 flex items-center justify-between gap-3 shrink-0">
          <span class="text-[11px] text-gray-400 hidden sm:inline">
            Gunakan hasil verifikasi ini sebagai dasar menyetujui atau menolak cuti Tukar Off.
          </span>
          <button
            type="button"
            class="w-full sm:w-auto px-5 py-2 rounded-xl text-xs font-semibold text-gray-700 bg-white hover:bg-gray-100 border border-gray-300 transition shadow-xs ml-auto cursor-pointer"
            @click="emit('close')"
          >
            Tutup
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
