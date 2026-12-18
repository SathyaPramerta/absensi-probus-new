export function getDeptColor(deptName) {
  if (!deptName || deptName === '-') {
    return 'bg-gray-500/10 text-gray-400 border-gray-500/20'
  }
  const lower = deptName.trim().toLowerCase()

  const mappings = [
    ['it', 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'],
    ['tech', 'bg-emerald-500/10 text-emerald-400 border-emerald-500/20'],
    ['dev', 'bg-teal-500/10 text-teal-400 border-teal-500/20'],
    ['produksi', 'bg-indigo-500/10 text-indigo-400 border-indigo-500/20'],
    ['product', 'bg-indigo-500/10 text-indigo-400 border-indigo-500/20'],
    ['operasional', 'bg-amber-500/10 text-amber-400 border-amber-500/20'],
    ['operation', 'bg-amber-500/10 text-amber-400 border-amber-500/20'],
    ['ops', 'bg-amber-500/10 text-amber-400 border-amber-500/20'],
    ['ob', 'bg-rose-500/10 text-rose-400 border-rose-500/20'],
    ['office boy', 'bg-rose-500/10 text-rose-400 border-rose-500/20'],
    ['cleaning', 'bg-rose-500/10 text-rose-400 border-rose-500/20'],
    ['ga', 'bg-rose-500/10 text-rose-400 border-rose-500/20'],
    ['general', 'bg-rose-500/10 text-rose-400 border-rose-500/20'],
    ['finance', 'bg-cyan-500/10 text-cyan-400 border-cyan-500/20'],
    ['keuangan', 'bg-cyan-500/10 text-cyan-400 border-cyan-500/20'],
    ['accounting', 'bg-sky-500/10 text-sky-400 border-sky-500/20'],
    ['akuntansi', 'bg-sky-500/10 text-sky-400 border-sky-500/20'],
    ['hr', 'bg-purple-500/10 text-purple-400 border-purple-500/20'],
    ['personalia', 'bg-purple-500/10 text-purple-400 border-purple-500/20'],
    ['sdm', 'bg-purple-500/10 text-purple-400 border-purple-500/20'],
    ['sales', 'bg-orange-500/10 text-orange-400 border-orange-500/20'],
    ['penjualan', 'bg-orange-500/10 text-orange-400 border-orange-500/20'],
    ['marketing', 'bg-pink-500/10 text-pink-400 border-pink-500/20'],
    ['pemasaran', 'bg-pink-500/10 text-pink-400 border-pink-500/20'],
    ['logistik', 'bg-yellow-500/10 text-yellow-400 border-yellow-500/20'],
    ['warehouse', 'bg-yellow-500/10 text-yellow-400 border-yellow-500/20'],
    ['gudang', 'bg-yellow-500/10 text-yellow-400 border-yellow-500/20'],
    ['legal', 'bg-violet-500/10 text-violet-400 border-violet-500/20'],
    ['security', 'bg-red-500/10 text-red-400 border-red-500/20'],
    ['satpam', 'bg-red-500/10 text-red-400 border-red-500/20'],
  ]

  for (const [key, cls] of mappings) {
    if (lower.includes(key)) {
      return cls
    }
  }

  const palette = [
    'bg-emerald-500/10 text-emerald-400 border-emerald-500/20',
    'bg-blue-500/10 text-blue-400 border-blue-500/20',
    'bg-orange-500/10 text-orange-400 border-orange-500/20',
    'bg-amber-500/10 text-amber-400 border-amber-500/20',
    'bg-cyan-500/10 text-cyan-400 border-cyan-500/20',
    'bg-pink-500/10 text-pink-400 border-pink-500/20',
    'bg-indigo-500/10 text-indigo-400 border-indigo-500/20',
    'bg-rose-500/10 text-rose-400 border-rose-500/20',
    'bg-teal-500/10 text-teal-400 border-teal-500/20',
    'bg-lime-500/10 text-lime-400 border-lime-500/20',
    'bg-sky-500/10 text-sky-400 border-sky-500/20',
    'bg-violet-500/10 text-violet-400 border-violet-500/20',
  ]

  let hash = 0
  for (let i = 0; i < lower.length; i++) {
    hash = (hash * 31 + lower.charCodeAt(i)) | 0
  }
  return palette[Math.abs(hash) % palette.length]
}

export function adminLeaveCategoryStyle(category) {
  const styles = {
    Cuti: 'bg-emerald-500/10 text-emerald-300 border-emerald-500/20',
    'Tukar PH': 'bg-indigo-500/10 text-indigo-300 border-indigo-500/20',
    'Public Holiday': 'bg-purple-500/10 text-purple-300 border-purple-500/20',
    'Izin Meninggalkan Tugas': 'bg-amber-500/10 text-amber-300 border-amber-500/20',
    'Cuti Khusus': 'bg-teal-500/10 text-teal-300 border-teal-500/20',
    'Izin Pulang Cepat': 'bg-sky-500/10 text-sky-300 border-sky-500/20',
    'Izin Datang Terlambat': 'bg-orange-500/10 text-orange-300 border-orange-500/20',
    Sakit: 'bg-amber-500/10 text-amber-300 border-amber-500/20',
  }
  return styles[category] || 'bg-white/10 text-gray-300 border-white/10'
}
