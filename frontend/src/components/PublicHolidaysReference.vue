<script setup>
defineProps({
  holidays: { type: Array, default: () => [] },
  availableYears: { type: Array, default: () => [] },
  selectedYear: { type: Number, required: true },
  userReligion: { type: String, default: '' },
  subtitle: { type: String, default: 'Acuan libur resmi' },
  showHint: { type: Boolean, default: false },
})

const emit = defineEmits(['change-year'])

function formatHolidayDate(dateStr) {
  if (!dateStr) return '-'
  const d = new Date(`${dateStr.slice(0, 10)}T00:00:00`)
  if (Number.isNaN(d.getTime())) return dateStr
  return new Intl.DateTimeFormat('id-ID', {
    day: '2-digit',
    month: 'short',
    year: 'numeric',
    weekday: 'short',
  }).format(d)
}
</script>

<template>
  <div class="bg-white border border-gray-200/80 rounded-2xl p-5 shadow-sm sticky top-24">
    <div class="flex items-center justify-between gap-2 mb-3 pb-3 border-b border-gray-100">
      <div class="flex items-center gap-2 min-w-0">
        <span class="p-2 rounded-xl bg-blue-50 text-blue-600 shrink-0">
          <svg class="w-4 h-4" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z" />
          </svg>
        </span>
        <div class="min-w-0">
          <h3 class="text-sm font-bold text-gray-900 leading-tight truncate">Referensi PH</h3>
          <p class="text-[11px] text-gray-500 truncate">
            {{ userReligion ? `Agama ${userReligion}` : subtitle }}
          </p>
        </div>
      </div>

      <select
        :value="selectedYear"
        aria-label="Pilih tahun referensi hari libur"
        class="text-xs font-semibold px-2.5 py-1 rounded-lg bg-slate-100 border border-gray-200 text-gray-700 focus:outline-none focus:border-blue-500 cursor-pointer shrink-0"
        @change="emit('change-year', Number($event.target.value))"
      >
        <option v-for="yr in availableYears" :key="yr" :value="yr">
          {{ yr }}
        </option>
      </select>
    </div>

    <p v-if="showHint" class="text-xs text-gray-500 mb-3">
      Acuan tanggal saat mengajukan <strong>Public Holiday</strong> atau <strong>Tukar PH</strong>.
    </p>

    <div v-if="holidays.length" class="divide-y divide-gray-100 rounded-xl border border-gray-100 bg-slate-50">
      <div v-for="ph in holidays" :key="ph.id" class="px-3 py-2.5 text-xs">
        <div class="font-semibold text-gray-900">{{ ph.name }}</div>
        <div class="text-[11px] text-gray-500 mt-0.5">
          <span class="text-blue-600 font-medium">{{ formatHolidayDate(ph.holiday_date) }}</span>
          <span v-if="!userReligion && ph.religion"> · {{ ph.religion }}</span>
        </div>
        <div v-if="ph.description" class="text-[11px] text-gray-400 mt-0.5">{{ ph.description }}</div>
      </div>
    </div>
    <div v-else class="text-center py-6 text-gray-400 text-xs">
      Belum ada master hari libur untuk tahun {{ selectedYear }}.
    </div>
  </div>
</template>
