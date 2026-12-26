<script setup lang="ts">
import { computed } from 'vue'
import type { VocabEntryDetail } from '../data/vocab'

export interface WordPreviewProps {
  entry: VocabEntryDetail
}

const props = defineProps<WordPreviewProps>()
const hasExamples = computed(() => props.entry.examples.length > 0)

function playAudio() {
  if (!props.entry.audioUrl) return
  new Audio(props.entry.audioUrl).play().catch(() => {})
}
</script>

<template>
  <article class="preview-panel" aria-label="词条预览">
    <div class="preview-title-row">
      <h3 class="preview-term">{{ props.entry.term }}</h3>
      <span class="badge badge-neutral">来源：{{ props.entry.source }}</span>
    </div>

    <button
      class="btn btn-secondary audio-button"
      type="button"
      :aria-label="`播放 ${props.entry.term} 发音`"
      @click="playAudio"
    >
      <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="M4 10v4h3l4 3.5v-11L7 10H4Z" />
        <path d="M15 9.5a4 4 0 0 1 0 5" />
        <path d="M17.5 7a7.5 7.5 0 0 1 0 10" />
      </svg>
      {{ props.entry.phonetic }}
    </button>

    <hr class="divider" />

    <section aria-labelledby="defs-heading">
      <h4 id="defs-heading" class="eyebrow">释义</h4>
      <ul class="def-list">
        <li v-for="definition in props.entry.definitions" :key="definition.meaning" class="def-item">
          <span class="badge badge-accent pos">{{ definition.partOfSpeech }}</span>
          <p class="def-text">{{ definition.meaning }}</p>
        </li>
      </ul>
    </section>

    <template v-if="hasExamples">
      <hr class="divider" />

      <section aria-labelledby="examples-heading">
        <h4 id="examples-heading" class="eyebrow">例句</h4>
        <ul class="example-list">
          <li v-for="example in props.entry.examples" :key="example" class="example">{{ example }}</li>
        </ul>
      </section>
    </template>
  </article>
</template>
