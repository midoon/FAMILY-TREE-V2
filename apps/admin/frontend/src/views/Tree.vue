<script setup lang="ts">
import { computed, ref } from 'vue'
import Node from './Node.vue'
const props = defineProps<{ data: any }>()
const picked = ref<any>(null)
const byId = computed(() => new Map<number, any>(props.data.persons.map((p: any) => [p.id, p])))
const root = computed(() => {
  const { parentageGroups: groups, adoptions, marriages, rootPersonId } = props.data
  const get = (id: number) => byId.value.get(id)
  // Posisi utama (PRD 6.7): lineage, di samping anchor, orang tua angkat, orang tua biologis.
  const placed = new Set<number>([rootPersonId, ...groups.filter((g: any) => g.lineageParentId).flatMap((g: any) => g.children.map((c: any) => c.childId)),
    ...marriages.filter((m: any) => m.codeAnchorPersonId).map((m: any) => m.codeAnchorPersonId === m.person1Id ? m.person2Id : m.person1Id)])
  const kids = new Map<number, any[]>()
  const add = (p: number, id: number, adopted = false) => kids.set(p, [...(kids.get(p) ?? []), { id, adopted }])
  groups.forEach((g: any) => g.lineageParentId && g.children.forEach((c: any) => add(g.lineageParentId, c.childId)))
  adoptions.filter((a: any) => a.status === 'active' && a.isDisplayParent && !placed.has(a.childId))
    .forEach((a: any) => { placed.add(a.childId); add(a.parentId, a.childId, true) })
  groups.forEach((g: any) => !g.lineageParentId && g.children.forEach((c: any) => !placed.has(c.childId) && add(g.parent1Id, c.childId)))
  const build = (id: number, adopted = false): any => ({
    person: get(id), adopted,
    spouses: marriages.filter((m: any) => m.codeAnchorPersonId === id).map((m: any) => get(m.person1Id === id ? m.person2Id : m.person1Id)),
    children: (kids.get(id) ?? []).map(k => build(k.id, k.adopted)),
  })
  return build(rootPersonId)
})
// Relasi lain ditampilkan sebagai keterangan, bukan salinan node.
const related = computed(() => {
  const id = picked.value.id, name = (i: number) => byId.value.get(i)?.displayName
  return [
    ...props.data.marriages.filter((m: any) => m.person1Id === id || m.person2Id === id).map((m: any) => ['Pasangan', name(m.person1Id === id ? m.person2Id : m.person1Id)]),
    ...props.data.parentageGroups.filter((g: any) => g.children.some((c: any) => c.childId === id)).flatMap((g: any) => [g.parent1Id, g.parent2Id].filter(Boolean).map((i: number) => ['Orang tua', name(i)])),
    ...props.data.adoptions.filter((a: any) => a.childId === id).map((a: any) => ['Orang tua angkat', name(a.parentId)]),
  ]
})
</script>
<template>
  <div class="overflow-auto pb-48"><ul><Node :node="root" @pick="picked = $event" /></ul></div>
  <section v-if="picked" class="fixed right-4 bottom-4 w-72 rounded-lg overflow-hidden bg-white shadow-2xl border border-line">
    <header class="flex justify-between bg-side text-white px-4 py-2">{{ picked.displayName }}<button aria-label="Tutup" class="cursor-pointer" @click="picked = null">✕</button></header>
    <dl class="p-4 grid grid-cols-2 gap-2">
      <dt class="text-gray-500">Kode</dt><dd>{{ picked.familyCode ?? '-' }}</dd>
      <dt class="text-gray-500">Kota</dt><dd>{{ picked.city ?? '-' }}</dd>
      <template v-for="([k, v], i) in related" :key="i"><dt class="text-gray-500">{{ k }}</dt><dd>{{ v }}</dd></template>
    </dl>
  </section>
</template>
