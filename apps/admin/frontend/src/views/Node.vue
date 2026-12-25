<script setup lang="ts">
import { ref } from 'vue'
defineProps<{ node: any }>()
defineEmits<{ pick: [p: any] }>()
const open = ref(true)
</script>
<template>
  <li class="relative pl-5 border-l border-gray-300 last:border-transparent before:absolute before:left-0 before:top-0 before:h-5 before:w-4 before:border-b before:border-l before:border-gray-300">
    <div class="flex items-center gap-2 py-1 whitespace-nowrap">
      <button v-if="node.children.length" class="btn !px-2 !py-0" :aria-expanded="open" aria-label="Buka tutup cabang" @click="open = !open">{{ open ? '−' : '+' }}</button>
      <button class="btn" :class="node.person.isDeceased && 'text-gray-400'" @click="$emit('pick', node.person)">
        <span class="text-accent mr-2">{{ node.person.familyCode }}</span>{{ node.person.displayName }}<small v-if="node.adopted" class="ml-2 text-amber-700">angkat</small>
      </button>
      <button v-for="s in node.spouses" :key="s.id" class="btn border-dashed" @click="$emit('pick', s)">{{ s.displayName }}</button>
    </div>
    <ul v-if="open" class="ml-3"><Node v-for="c in node.children" :key="c.person.id" :node="c" @pick="$emit('pick', $event)" /></ul>
  </li>
</template>
