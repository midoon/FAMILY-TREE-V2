<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { api } from './api'
import Dashboard from './views/Dashboard.vue'
import Members from './views/Members.vue'
import Relations from './views/Relations.vue'
import Tree from './views/Tree.vue'
const pages = { Dashboard, Anggota: Members, Relasi: Relations, 'Pohon keluarga': Tree }
const page = ref<keyof typeof pages>('Dashboard')
const data = ref<any>(null), error = ref('')
async function load() {
  try { data.value = await api('/tree'); error.value = '' } catch (e: any) { error.value = e.message }
}
async function run(fn: () => Promise<unknown>) {
  try { await fn(); await load() } catch (e: any) { error.value = e.message }
}
onMounted(load)
</script>
<template>
  <div class="flex min-h-screen flex-col md:flex-row">
    <aside class="bg-side text-gray-400 p-3 md:w-52 md:shrink-0">
      <p class="text-white font-semibold text-base px-3 py-2">Silsilah Kasdho</p>
      <nav class="flex md:flex-col gap-1 overflow-x-auto">
        <button v-for="(_, name) in pages" :key="name" @click="page = name"
          class="text-left whitespace-nowrap rounded-md px-3 py-2 cursor-pointer hover:text-white"
          :class="page === name && 'bg-white/10 text-white'">{{ name }}</button>
      </nav>
    </aside>
    <main class="flex-1 min-w-0 p-6">
      <h1 class="text-2xl font-semibold mb-5">{{ page }}</h1>
      <p v-if="error" role="alert" class="mb-4 text-red-600">{{ error }}</p>
      <component :is="pages[page]" v-if="data" :data="data" :run="run" />
      <p v-else-if="!error">Memuat data…</p>
    </main>
  </div>
</template>
