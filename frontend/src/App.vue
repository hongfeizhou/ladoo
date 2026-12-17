<script setup lang="ts">
import { useRoute } from 'vue-router'
import OdooNavbar from '@/components/shell/OdooNavbar.vue'
import { useSessionStore } from '@/stores/session'

const route = useRoute()
const store = useSessionStore()
</script>

<template>
  <div class="min-h-screen flex flex-col">
    <OdooNavbar v-if="store.isAuthenticated && !route.meta.public" />
    <div class="flex-1">
      <RouterView />
    </div>
  </div>
</template>
