<script setup lang="ts">
import { computed } from 'vue'
const props = defineProps<{ data: any }>()
const stats = computed(() => {
  const p = props.data.persons
  return [['Total anggota', p.length], ['Keturunan (A)', p.filter((x: any) => x.familyRole === 'A').length],
    ['Menantu (M)', p.filter((x: any) => x.familyRole === 'M').length], ['Meninggal', p.filter((x: any) => x.isDeceased).length]]
})
</script>
<template>
  <div class="grid grid-cols-2 lg:grid-cols-4 gap-px bg-line border border-line">
    <div v-for="[label, n] in stats" :key="label" class="bg-white p-5">
      <p class="text-2xl font-semibold">{{ n }}</p><p class="text-gray-500">{{ label }}</p>
    </div>
  </div>
</template>
