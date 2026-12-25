const BASE = 'http://localhost:8080/api'

export async function api(path: string, method = 'GET', body?: unknown) {
  const res = await fetch(BASE + path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : undefined,
    body: body ? JSON.stringify(body) : undefined,
  })
  const data = res.status === 204 ? null : await res.json()
  if (!res.ok) throw new Error(data.message)
  return data
}

// Alur backend: preview (dryRun), konfirmasi, lalu kirim dengan previewToken.
export async function mutate(path: string, method: string, body?: unknown) {
  const p = await api(`${path}?dryRun=true`, method, body)
  const list = p.changes.map((c: any) => `${c.fullName}: ${c.oldCode ?? '-'} → ${c.newCode ?? '-'} (${c.newRole ?? '-'})`)
  if (list.length && !confirm('Perubahan yang akan disimpan:\n' + list.join('\n'))) return
  await api(`${path}?previewToken=${p.previewToken ?? ''}`, method, body)
}
