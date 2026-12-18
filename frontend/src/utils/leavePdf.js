function escapeHtml(str) {
  return String(str ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
}

export function openLeavePdfPreview(payload) {
  if (!payload) return
  const rowsHtml = (payload.items || [])
    .map(
      (it, idx) => `
      <tr>
        <td style="padding:8px;border:1px solid #cbd5e1;text-align:center;">${idx + 1}</td>
        <td style="padding:8px;border:1px solid #cbd5e1;">${escapeHtml(it.category)}</td>
        <td style="padding:8px;border:1px solid #cbd5e1;">${escapeHtml(it.period)}</td>
        <td style="padding:8px;border:1px solid #cbd5e1;text-align:center;">${escapeHtml(it.days)} hari</td>
        <td style="padding:8px;border:1px solid #cbd5e1;">${escapeHtml(it.note)}</td>
      </tr>`,
    )
    .join('')

  const html = `<!DOCTYPE html>
<html lang="id">
<head>
  <meta charset="UTF-8" />
  <title>${escapeHtml(payload.doc_number)} — Formulir Cuti/Izin</title>
  <style>
    body { font-family: Arial, sans-serif; color: #0f172a; padding: 32px; max-width: 780px; margin: 0 auto; }
    h1 { font-size: 18px; margin: 0 0 4px; }
    .sub { color: #475569; font-size: 12px; margin-bottom: 20px; }
    table { width: 100%; border-collapse: collapse; margin-top: 12px; font-size: 13px; }
    .meta td { padding: 5px 8px; font-size: 13px; }
    .badge { display: inline-block; padding: 3px 10px; border-radius: 999px; background: #dcfce7; color: #166534; font-weight: bold; font-size: 11px; }
    @media print { .no-print { display: none; } }
  </style>
</head>
<body>
  <div style="display:flex;justify-content:space-between;align-items:center;border-bottom:2px solid #0f172a;padding-bottom:12px;margin-bottom:18px;">
    <div>
      <h1>FORMULIR PENGAJUAN CUTI / IZIN</h1>
      <div class="sub">No. Dokumen: <strong>${escapeHtml(payload.doc_number)}</strong> · Diajukan: ${escapeHtml(payload.created_at)}</div>
    </div>
    <span class="badge">${escapeHtml(payload.status_label)}</span>
  </div>
  <table class="meta">
    <tr><td width="160"><strong>Nama Staf</strong></td><td>: ${escapeHtml(payload.staff_name)} (${escapeHtml(payload.staff_email)})</td></tr>
    <tr><td><strong>Departemen</strong></td><td>: ${escapeHtml(payload.department)}</td></tr>
    <tr><td><strong>Jabatan</strong></td><td>: ${escapeHtml(payload.position)}</td></tr>
    <tr><td><strong>Rentang Tanggal</strong></td><td>: ${escapeHtml(payload.date_range)} (${escapeHtml(payload.total_days)} hari kerja)</td></tr>
    <tr><td><strong>Alasan</strong></td><td>: ${escapeHtml(payload.reason)}</td></tr>
  </table>
  <h3 style="margin-top:20px;font-size:14px;">Rincian Kategori</h3>
  <table>
    <thead>
      <tr style="background:#f1f5f9;">
        <th style="padding:8px;border:1px solid #cbd5e1;">No</th>
        <th style="padding:8px;border:1px solid #cbd5e1;text-align:left;">Kategori</th>
        <th style="padding:8px;border:1px solid #cbd5e1;text-align:left;">Periode</th>
        <th style="padding:8px;border:1px solid #cbd5e1;">Durasi</th>
        <th style="padding:8px;border:1px solid #cbd5e1;text-align:left;">Catatan</th>
      </tr>
    </thead>
    <tbody>${rowsHtml}</tbody>
  </table>
  <div style="margin-top:24px;padding:12px;background:#f8fafc;border:1px solid #e2e8f0;border-radius:8px;font-size:12px;">
    <div><strong>Disetujui oleh:</strong> ${escapeHtml(payload.approver_name)}</div>
    <div><strong>Waktu Persetujuan:</strong> ${escapeHtml(payload.action_at)}</div>
    <div><strong>Catatan Persetujuan:</strong> ${escapeHtml(payload.action_note)}</div>
  </div>
  <div class="no-print" style="margin-top:20px;text-align:right;">
    <button onclick="window.print()" style="padding:8px 16px;background:#0f172a;color:#fff;border:none;border-radius:6px;cursor:pointer;">Cetak / Simpan PDF</button>
  </div>
</body>
</html>`

  const win = window.open('', '_blank', 'width=860,height=720')
  if (win) {
    win.document.write(html)
    win.document.close()
  }
}
