<script setup lang="ts">
import { RouterView } from 'vue-router'
import AppTitlebar from './components/AppTitlebar.vue'
import AppSidebar from './components/AppSidebar.vue'
</script>

<template>
  <div class="window">
    <AppTitlebar />
    <div class="window-body">
      <div class="app">
        <AppSidebar />
        <main class="main">
          <RouterView />
        </main>
      </div>
    </div>
  </div>
</template>
