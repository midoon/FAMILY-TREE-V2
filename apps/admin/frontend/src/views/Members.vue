<script setup lang="ts">
import { ref, computed } from 'vue'
import { api } from '../api'
const props = defineProps<{ data: any; run: (f: () => Promise<unknown>) => Promise<void> }>()
const q = ref(''), form = ref<any>(null)
const rows = computed(() => props.data.persons.filter((p: any) =>
  `${p.fullName} ${p.familyCode ?? ''}`.toLowerCase().includes(q.value.toLowerCase())))
const edit = (p: any = {}) => form.value = { id: p.id, fullName: p.fullName ?? '', city: p.city ?? '', isDeceased: !!p.isDeceased }
function save() {
  const { id, city, ...rest } = form.value
  props.run(async () => {
    await api(id ? `/persons/${id}` : '/persons', id ? 'PATCH' : 'POST', { ...rest, city: city || null })
    form.value = null
  })
}
const remove = (p: any) => confirm(`Hapus ${p.fullName}?`) && props.run(() => api(`/persons/${p.id}`, 'DELETE'))
</script>
<template>
  <div class="flex gap-2 mb-4">
    <input v-model="q" class="field flex-1 max-w-xs" placeholder="Cari nama atau kode" aria-label="Cari">
    <button class="btn btn-dark ml-auto" @click="edit()">Tambah anggota</button>
  </div>
  <form v-if="form" class="flex flex-wrap items-center gap-2 mb-4" @submit.prevent="save">
    <input v-model.trim="form.fullName" required class="field" placeholder="Nama lengkap">
    <input v-model="form.city" class="field" placeholder="Kota">
    <label><input v-model="form.isDeceased" type="checkbox" class="accent-accent"> Meninggal</label>
    <button class="btn btn-dark">Simpan</button><button type="button" class="btn" @click="form = null">Batal</button>
  </form>
  <div class="overflow-x-auto">
    <table class="w-full">
      <thead><tr><th>Kode</th><th>Nama</th><th>Kota</th><th></th></tr></thead>
      <tbody>
        <tr v-for="p in rows" :key="p.id" class="hover:bg-gray-50">
          <td>{{ p.familyCode ?? '-' }}</td><td>{{ p.displayName }}</td><td>{{ p.city ?? '-' }}</td>
          <td class="text-right whitespace-nowrap"><button class="btn" @click="edit(p)">Ubah</button> <button class="btn text-red-600" @click="remove(p)">Hapus</button></td>
        </tr>
      </tbody>
    </table>
    <p v-if="!rows.length" class="p-3 text-gray-500">Tidak ada anggota yang cocok.</p>
  </div>
</template>
