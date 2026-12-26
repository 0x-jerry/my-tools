<script setup lang="ts">
import { RouterLink } from 'vue-router'
</script>

<template>
  <header class="titlebar">
    <div class="titlebar-left">
      <RouterLink class="brand" to="/" aria-label="My Tools 首页">
        <img class="brand-mark" src="/icon.svg" alt="" aria-hidden="true" />
        <span class="brand-name">My Tools</span>
      </RouterLink>
      <span class="chrome-iconbtn" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
          <rect x="3.5" y="4.5" width="17" height="15" rx="2.5" />
          <path d="M9 4.5v15" />
        </svg>
      </span>
    </div>

    <div class="titlebar-right">
      <span class="chrome-select" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
          <circle cx="12" cy="12" r="8.5" />
          <path d="M3.5 12h17M12 3.5c2.4 2.3 3.6 5.2 3.6 8.5s-1.2 6.2-3.6 8.5c-2.4-2.3-3.6-5.2-3.6-8.5S9.6 5.8 12 3.5Z" />
        </svg>
        <span>中文</span>
        <svg class="chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="m6 9 6 6 6-6" />
        </svg>
      </span>
      <span class="chrome-select" aria-hidden="true">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round">
          <rect x="3.5" y="4.5" width="17" height="11.5" rx="2" />
          <path d="M8.5 20h7M12 16v4" />
        </svg>
        <span>跟随系统</span>
        <svg class="chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">
          <path d="m6 9 6 6 6-6" />
        </svg>
      </span>
      <div class="window-controls" aria-hidden="true">
        <span class="window-control">
          <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round">
            <path d="M3 8h10" />
          </svg>
        </span>
        <span class="window-control">
          <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25">
            <rect x="3" y="3" width="10" height="10" rx="1" />
          </svg>
        </span>
        <span class="window-control window-close">
          <svg viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round">
            <path d="m4 4 8 8M12 4l-8 8" />
          </svg>
        </span>
      </div>
    </div>
  </header>
</template>
