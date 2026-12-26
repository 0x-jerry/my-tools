<script setup lang="ts">
import { RouterLink, useRoute } from 'vue-router'

const route = useRoute()

function ariaCurrent(name: string): 'page' | undefined {
  return route.name === name ? 'page' : undefined
}
</script>

<template>
  <aside class="sidebar">
    <label class="sidebar-search">
      <span class="sr-only">搜索工具与词条</span>
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
        <circle cx="11" cy="11" r="6.5" />
        <path d="m16.2 16.2 4.1 4.1" />
      </svg>
      <input type="search" placeholder="搜索工具与词条..." />
      <kbd>Ctrl+K</kbd>
    </label>

    <nav class="sidebar-nav" aria-label="主导航">
      <RouterLink class="nav-item" to="/" :aria-current="ariaCurrent('home')">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
          <path d="M3.5 10.5 12 3.8l8.5 6.7" />
          <path d="M5.5 9.5V20h13V9.5" />
          <path d="M9.8 20v-5.6h4.4V20" />
        </svg>
        <span>首页</span>
      </RouterLink>
      <RouterLink class="nav-item" to="/vocab" :aria-current="ariaCurrent('vocab')">
        <span class="nav-glyph" aria-hidden="true">Aa</span>
        <span>生词本</span>
      </RouterLink>
    </nav>

    <div class="sidebar-bottom">
      <a class="nav-item" href="#">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
          <path d="M12.22 2h-.44a2 2 0 0 0-2 2v.18a2 2 0 0 1-1 1.73l-.43.25a2 2 0 0 1-2 0l-.15-.08a2 2 0 0 0-2.73.73l-.22.38a2 2 0 0 0 .73 2.73l.15.1a2 2 0 0 1 1 1.72v.51a2 2 0 0 1-1 1.74l-.15.09a2 2 0 0 0-.73 2.73l.22.38a2 2 0 0 0 2.73.73l.15-.08a2 2 0 0 1 2 0l.43.25a2 2 0 0 1 1 1.73V20a2 2 0 0 0 2 2h.44a2 2 0 0 0 2-2v-.18a2 2 0 0 1 1-1.73l.43-.25a2 2 0 0 1 2 0l.15.08a2 2 0 0 0 2.73-.73l.22-.38a2 2 0 0 0-.73-2.73l-.15-.09a2 2 0 0 1-1-1.74v-.5a2 2 0 0 1 1-1.74l.15-.09a2 2 0 0 0 .73-2.73l-.22-.38a2 2 0 0 0-2.73-.73l-.15.08a2 2 0 0 1-2 0l-.43-.25a2 2 0 0 1-1-1.73V4a2 2 0 0 0-2-2z" />
          <circle cx="12" cy="12" r="3" />
        </svg>
        <span>设置</span>
      </a>
      <a class="nav-item" href="#">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="8.5" />
          <path d="M12 11v5M12 8.2v.1" />
        </svg>
        <span>关于</span>
      </a>
    </div>
  </aside>
</template>
