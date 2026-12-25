<script setup lang="ts">
import { reactive, ref } from 'vue'
import { api, mutate } from '../api'
const props = defineProps<{ data: any; run: (f: () => Promise<unknown>) => Promise<void> }>()
const kind = ref('child')
const f = reactive<any>({ a: null, b: null, c: null, order: null, orderB: 1, lineage: null })
function save() {
  props.run(async () => {
    if (kind.value === 'marriage')
      return mutate('/marriages', 'POST', { person1Id: f.a, person2Id: f.b, person1Order: f.order || 1, person2Order: f.orderB || 1 })
    if (kind.value === 'adoption')
      return mutate('/adoptions', 'POST', { parentId: f.a, childId: f.c, isDisplayParent: true })
    const ids = [f.a, f.b].filter(Boolean).sort((x, y) => x - y)
    let g = props.data.parentageGroups.find((g: any) => g.parent1Id === ids[0] && (g.parent2Id ?? null) === (ids[1] ?? null))
    // Kelompok orang tua disimpan lebih dulu, lalu anaknya.
    if (!g) {
      await mutate('/parentage-groups', 'POST', { parent1Id: ids[0], parent2Id: ids[1] ?? null, lineageParentId: f.lineage })
      g = (await api(`/parentage-groups?personId=${ids[0]}`)).find((x: any) => (x.parent2Id ?? null) === (ids[1] ?? null))
    }
    if (g) await mutate(`/parentage-groups/${g.id}/children`, 'POST', { childId: f.c, childOrder: f.order || null })
  })
}
</script>
<template>
  <form class="grid gap-3 max-w-md" @submit.prevent="save">
    <select v-model="kind" class="field" aria-label="Jenis relasi">
      <option value="child">Anak biologis</option><option value="adoption">Anak angkat</option><option value="marriage">Pernikahan</option>
    </select>
    <label class="grid gap-1">{{ kind === 'marriage' ? 'Pasangan pertama' : 'Orang tua' }}
      <select v-model="f.a" required class="field"><option v-for="p in data.persons" :key="p.id" :value="p.id">{{ p.displayName }}</option></select></label>
    <label v-if="kind !== 'adoption'" class="grid gap-1">{{ kind === 'marriage' ? 'Pasangan kedua' : 'Orang tua kedua (opsional)' }}
      <select v-model="f.b" :required="kind === 'marriage'" class="field"><option :value="null">-</option><option v-for="p in data.persons" :key="p.id" :value="p.id">{{ p.displayName }}</option></select></label>
    <label v-if="kind !== 'marriage'" class="grid gap-1">Anak
      <select v-model="f.c" required class="field"><option v-for="p in data.persons" :key="p.id" :value="p.id">{{ p.displayName }}</option></select></label>
    <label v-if="kind === 'child'" class="grid gap-1">Garis keturunan (wajib jika keduanya A)
      <select v-model="f.lineage" class="field"><option :value="null">Otomatis</option><option v-for="p in data.persons.filter((p: any) => p.id === f.a || p.id === f.b)" :key="p.id" :value="p.id">{{ p.displayName }}</option></select></label>
    <label v-if="kind !== 'adoption'" class="grid gap-1">{{ kind === 'child' ? 'Anak ke-' : 'Pernikahan ke- (pasangan pertama)' }}<input v-model.number="f.order" type="number" min="1" class="field"></label>
    <label v-if="kind === 'marriage'" class="grid gap-1">Pernikahan ke- (pasangan kedua)<input v-model.number="f.orderB" type="number" min="1" class="field"></label>
    <button class="btn btn-dark">Simpan relasi</button>
  </form>
</template>
