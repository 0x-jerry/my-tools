<script setup lang="ts">
import ToolCard from '../components/ToolCard.vue'
import { tools } from '../data/tools'
</script>

<template>
  <div class="page">
    <div class="page-header">
      <div>
        <h1>首页</h1>
        <p class="page-subtitle">选择下面的工具开始使用。所有数据都保存在这台电脑上。</p>
      </div>
      <span class="pill-button">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <rect x="4" y="4" width="6.5" height="6.5" rx="1" />
          <rect x="13.5" y="4" width="6.5" height="6.5" rx="1" />
          <rect x="4" y="13.5" width="6.5" height="6.5" rx="1" />
          <rect x="13.5" y="13.5" width="6.5" height="6.5" rx="1" />
        </svg>
        {{ tools.length }} 个工具
      </span>
    </div>

    <div class="tool-grid">
      <ToolCard v-for="tool in tools" :key="tool.id" :tool="tool" />
    </div>
  </div>
</template>
