<script setup>
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'

const props = defineProps({
  open: { type: Boolean, default: false },
  url: { type: String, default: '' },
  staffName: { type: String, default: 'Staf' },
  dateRange: { type: String, default: '-' },
  reason: { type: String, default: '-' },
})

const emit = defineEmits(['close'])

const loading = ref(true)
const loadError = ref(false)

const isPdf = computed(() => /\.pdf($|\?)/i.test(props.url || ''))
const fileTypeLabel = computed(() => (isPdf.value ? 'PDF' : 'GAMBAR'))

watch(
  () => [props.open, props.url],
  ([isOpen]) => {
    if (isOpen) {
      loading.value = true
      loadError.value = false
    }
  },
)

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
    class="fixed inset-0 z-50 overflow-y-auto bg-slate-950/80 backdrop-blur-md p-3 sm:p-6 transition-all duration-200"
    @click.self="emit('close')"
  >
    <div class="min-h-full flex items-center justify-center p-2 sm:p-4" @click.self="emit('close')">
      <div class="bg-slate-900 border border-slate-700/80 rounded-3xl max-w-4xl w-full shadow-2xl overflow-hidden flex flex-col max-h-[92vh] text-white">
        <!-- Modal Header -->
        <div class="px-5 py-4 sm:px-6 bg-slate-800/90 border-b border-slate-700/80 flex items-center justify-between gap-3 shrink-0">
          <div class="flex items-center gap-3 min-w-0">
            <div class="w-10 h-10 rounded-2xl bg-amber-500/15 border border-amber-500/30 text-amber-400 flex items-center justify-center text-lg shrink-0 shadow-inner">
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12h6m-3-3v6m-7 4h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v10a2 2 0 002 2z" />
              </svg>
            </div>
            <div class="min-w-0">
              <div class="flex items-center gap-2 flex-wrap">
                <h3 class="text-base sm:text-lg font-bold text-white tracking-tight">Surat Keterangan Dokter</h3>
                <span class="px-2 py-0.5 rounded text-[10px] font-bold uppercase tracking-wider bg-amber-500/20 text-amber-300 border border-amber-500/30">
                  {{ fileTypeLabel }}
                </span>
              </div>
              <p class="text-xs text-slate-400 truncate mt-0.5">
                <span class="font-semibold text-slate-200">{{ staffName || 'Staf' }}</span>
                <span class="mx-1 opacity-40">•</span>
                <span class="text-amber-400 font-medium">{{ dateRange || '-' }}</span>
              </p>
            </div>
          </div>

          <div class="flex items-center gap-2 shrink-0">
            <a
              :href="url"
              target="_blank"
              rel="noopener noreferrer"
              class="hidden sm:inline-flex items-center gap-1.5 px-3 py-1.5 rounded-xl text-xs font-semibold text-slate-200 bg-slate-700/60 hover:bg-slate-700 border border-slate-600/60 transition shadow-sm"
            >
              <svg class="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M10 6H6a2 2 0 00-2 2v10a2 2 0 002 2h10a2 2 0 002-2v-4M14 4h6m0 0v6m0-6L10 14" />
              </svg>
              <span>Buka Tab Baru</span>
            </a>

            <button
              type="button"
              class="w-9 h-9 rounded-xl bg-slate-700/50 hover:bg-slate-700 text-slate-400 hover:text-white flex items-center justify-center transition border border-slate-600/50 cursor-pointer"
              title="Tutup (ESC)"
              @click="emit('close')"
            >
              <svg class="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
              </svg>
            </button>
          </div>
        </div>

        <!-- Reason Strip -->
        <div class="px-5 py-2.5 sm:px-6 bg-slate-800/40 border-b border-slate-700/60 text-xs flex items-center gap-2 text-slate-300 shrink-0">
          <span class="text-amber-400 font-semibold shrink-0">Diagnosa / Alasan:</span>
          <span class="text-slate-200 truncate italic">{{ reason || '-' }}</span>
        </div>

        <!-- Modal Body -->
        <div class="relative flex-1 overflow-auto bg-slate-950/60 flex items-center justify-center p-3 sm:p-5 min-h-80">
          <div v-if="loading && !loadError" class="absolute inset-0 flex flex-col items-center justify-center bg-slate-950/70 z-10 text-slate-400">
            <svg class="animate-spin w-8 h-8 text-amber-500 mb-2.5" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8H4z" />
            </svg>
            <span class="text-xs font-medium tracking-wide">Memuat surat dokter...</span>
          </div>

          <div v-if="!isPdf && !loadError" class="w-full flex items-center justify-center">
            <img
              :src="url"
              alt="Surat Keterangan Dokter"
              class="max-h-[66vh] max-w-full rounded-2xl object-contain shadow-2xl border border-slate-800/80 bg-slate-900"
              @load="loading = false"
              @error="loading = false; loadError = true"
            />
          </div>

          <div v-else-if="isPdf && !loadError" class="w-full h-[66vh] flex flex-col">
            <iframe
              :src="url"
              class="w-full h-full rounded-2xl border border-slate-800 bg-white shadow-inner"
              @load="loading = false"
              @error="loading = false; loadError = true"
            ></iframe>
            <p class="text-[11px] text-slate-400 text-center mt-2 shrink-0">
              Dokumen PDF. Jika tidak tampil otomatis di browser Anda,
              <a :href="url" target="_blank" class="text-amber-400 hover:underline font-medium">klik di sini untuk melihat di tab baru</a>.
            </p>
          </div>

          <div v-else class="text-center py-12 px-4 space-y-3">
            <div class="w-12 h-12 mx-auto rounded-full bg-rose-500/10 text-rose-400 border border-rose-500/20 flex items-center justify-center text-xl">
              <svg class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-3L13.732 4c-.77-1.333-2.694-1.333-3.464 0L3.34 16c-.77 1.333.192 3 1.732 3z" />
              </svg>
            </div>
            <div class="text-sm font-semibold text-slate-200">Gagal memuat pratinjau dokumen</div>
            <a :href="url" target="_blank" class="inline-flex items-center gap-2 px-4 py-2 rounded-xl text-xs font-semibold text-white bg-amber-600 hover:bg-amber-700 shadow-md transition">
              Buka Dokumen Asli
            </a>
          </div>
        </div>

        <!-- Modal Footer -->
        <div class="px-5 py-3 sm:px-6 bg-slate-800/90 border-t border-slate-700/80 flex items-center justify-between gap-3 shrink-0">
          <span class="text-[11px] text-slate-400 hidden sm:inline">
            Tekan tombol <kbd class="px-1.5 py-0.5 rounded bg-slate-700 text-slate-300 text-[10px] font-mono border border-slate-600">ESC</kbd> atau klik area luar untuk menutup.
          </span>
          <button
            type="button"
            class="w-full sm:w-auto px-5 py-2 rounded-xl text-xs font-semibold text-slate-200 bg-slate-700/80 hover:bg-slate-700 hover:text-white border border-slate-600/60 transition shadow-sm ml-auto cursor-pointer"
            @click="emit('close')"
          >
            Tutup Pratinjau
          </button>
        </div>
      </div>
    </div>
  </div>
</template>
