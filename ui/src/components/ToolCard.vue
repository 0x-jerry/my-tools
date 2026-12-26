<script setup lang="ts">
import { RouterLink } from 'vue-router'
import type { ToolCardData } from '../data/tools'

export interface ToolCardProps {
  tool: ToolCardData
}

const props = defineProps<ToolCardProps>()
</script>

<template>
  <RouterLink class="tool-card" :to="props.tool.to">
    <div class="tool-card-head">
      <span class="tool-icon" aria-hidden="true">{{ props.tool.glyph }}</span>
      <span class="badge badge-accent">内置</span>
    </div>
    <div class="tool-card-body">
      <h2>{{ props.tool.name }}</h2>
      <p>{{ props.tool.description }}</p>
    </div>
    <div class="tool-card-foot">
      <div class="tool-tags">
        <span v-for="tag in props.tool.tags" :key="tag" class="tool-tag">{{ tag }}</span>
      </div>
      <span class="tool-open">
        打开
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M5 12h13M13 7l5 5-5 5" />
        </svg>
      </span>
    </div>
  </RouterLink>
</template>
