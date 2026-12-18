export function categoryBadgeClass(category) {
  switch (category) {
    case 'Cuti':
      return 'bg-emerald-50 text-emerald-700 border-emerald-200'
    case 'Tukar PH':
      return 'bg-indigo-50 text-indigo-700 border-indigo-200'
    case 'Public Holiday':
      return 'bg-purple-50 text-purple-700 border-purple-200'
    case 'Izin Meninggalkan Tugas':
      return 'bg-amber-50 text-amber-700 border-amber-200'
    case 'Cuti Khusus':
      return 'bg-teal-50 text-teal-700 border-teal-200'
    case 'Izin Pulang Cepat':
      return 'bg-sky-50 text-sky-700 border-sky-200'
    case 'Izin Datang Terlambat':
      return 'bg-orange-50 text-orange-700 border-orange-200'
    case 'Sakit':
      return 'bg-amber-50 text-amber-800 border-amber-200'
    default:
      return 'bg-gray-50 text-gray-700 border-gray-200'
  }
}

export function categoryBadgeClassDark(category) {
  switch (category) {
    case 'Cuti':
      return 'bg-emerald-500/15 text-emerald-400 border-emerald-500/30'
    case 'Tukar PH':
      return 'bg-indigo-500/15 text-indigo-400 border-indigo-500/30'
    case 'Public Holiday':
      return 'bg-purple-500/15 text-purple-400 border-purple-500/30'
    case 'Izin Meninggalkan Tugas':
      return 'bg-amber-500/15 text-amber-400 border-amber-500/30'
    case 'Cuti Khusus':
      return 'bg-teal-500/15 text-teal-400 border-teal-500/30'
    case 'Izin Pulang Cepat':
      return 'bg-sky-500/15 text-sky-400 border-sky-500/30'
    case 'Izin Datang Terlambat':
      return 'bg-orange-500/15 text-orange-400 border-orange-500/30'
    case 'Sakit':
      return 'bg-amber-500/15 text-amber-300 border-amber-500/30'
    default:
      return 'bg-white/10 text-gray-300 border-white/15'
  }
}

export function extractClaimDate(note, reason = '') {
  const text = `${note || ''} ${reason || ''}`.trim()
  if (!text) return ''
  const iso = text.match(/(\d{4})[-\/](\d{1,2})[-\/](\d{1,2})/)
  if (iso) {
    return `${iso[1]}-${iso[2].padStart(2, '0')}-${iso[3].padStart(2, '0')}`
  }
  const dmy = text.match(/(\d{1,2})[-\/](\d{1,2})[-\/](\d{4})/)
  if (dmy) {
    return `${dmy[3]}-${dmy[2].padStart(2, '0')}-${dmy[1].padStart(2, '0')}`
  }
  return ''
}

export function formatDateId(dateStr) {
  if (!dateStr) return '-'
  const d = new Date(`${dateStr.slice(0, 10)}T00:00:00`)
  if (Number.isNaN(d.getTime())) return dateStr
  return new Intl.DateTimeFormat('id-ID', { day: '2-digit', month: 'short', year: 'numeric' }).format(d)
}

export function formatShortDM(dateStr) {
  if (!dateStr) return '-'
  const d = new Date(`${dateStr.slice(0, 10)}T00:00:00`)
  if (Number.isNaN(d.getTime())) return dateStr
  return `${String(d.getDate()).padStart(2, '0')}/${String(d.getMonth() + 1).padStart(2, '0')}`
}

export function truncateText(str, max = 18) {
  if (!str) return ''
  return str.length > max ? `${str.slice(0, max)}...` : str
}
