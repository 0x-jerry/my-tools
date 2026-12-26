<script setup lang="ts">
import { computed, reactive, watch } from 'vue'
import CustomSelect from './CustomSelect.vue'
import WordPreview from './WordPreview.vue'
import type { VocabEntryDetail } from '../data/vocab'

export interface VocabEditorCardProps {
  mode: 'edit' | 'create'
  entry: VocabEntryDetail
  canGoPrevious?: boolean
  canGoNext?: boolean
}

export interface VocabEditorCardEmits {
  previous: []
  next: []
}

const props = withDefaults(defineProps<VocabEditorCardProps>(), {
  canGoPrevious: false,
  canGoNext: false,
})
const emit = defineEmits<VocabEditorCardEmits>()

const isEditing = computed(() => props.mode === 'edit')

const state = reactive({
  term: isEditing.value ? props.entry.term : '',
  source: isEditing.value ? props.entry.source : 'Free Dictionary',
})

watch(
  () => [props.mode, props.entry.term] as const,
  () => resetDraft(),
)

const title = computed(() => (isEditing.value ? '编辑词条' : '新增词条'))
const primaryLabel = computed(() => (isEditing.value ? '更新' : '保存'))
const sourceOptions = computed(() => {
  const values = new Set(['Free Dictionary', 'Wiktionary 中文', props.entry.source])
  return [...values]
    .filter((value) => Boolean(value))
    .map((value) => ({ value, label: value }))
})
const actionHint = computed(() =>
  isEditing.value
    ? `查询结果来自 ${state.source}，确认无误后点击更新。`
    : '查询结果来自当前字典来源，确认无误后点击保存。',
)

function resetDraft() {
  state.term = isEditing.value ? props.entry.term : ''
  state.source = isEditing.value ? props.entry.source : 'Free Dictionary'
}

function updateSource(value: string) {
  state.source = value
}

function goPrevious() {
  emit('previous')
}

function goNext() {
  emit('next')
}
</script>

<template>
  <section class="card editor-card" aria-labelledby="editor-card-title">
    <header class="editor-card-header">
      <div>
        <h2 id="editor-card-title">{{ title }}</h2>
      </div>
      <div v-if="isEditing" class="editor-card-actions">
        <button
          class="editor-nav-btn"
          type="button"
          aria-label="上一个词条"
          :disabled="!props.canGoPrevious"
          @click="goPrevious"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="m14.5 6-6 6 6 6" />
          </svg>
        </button>
        <button
          class="editor-nav-btn"
          type="button"
          aria-label="下一个词条"
          :disabled="!props.canGoNext"
          @click="goNext"
        >
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="m9.5 6 6 6-6 6" />
          </svg>
        </button>
      </div>
    </header>

    <div class="editor-card-body">
      <div class="editor-form">
        <div class="field">
          <label for="term">词条</label>
          <input
            id="term"
            class="input"
            type="text"
            v-model="state.term"
            placeholder="输入英文单词或生僻汉字"
            spellcheck="false"
          />
        </div>

        <div class="field">
          <label>字典来源</label>
          <div class="source-controls">
            <CustomSelect
              :model-value="state.source"
              :options="sourceOptions"
              aria-label="字典来源"
              @update:model-value="updateSource"
            />
            <button class="btn btn-secondary" type="button">重新查询</button>
          </div>
        </div>

        <div class="form-note">
          <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="M12 3.5 13.8 9l5.5 1.8-5.5 1.8L12 18l-1.8-5.4L4.7 10.8 10.2 9 12 3.5Z" />
          </svg>
          {{ actionHint }}
        </div>
      </div>

      <hr class="divider" />

      <WordPreview v-if="isEditing" :entry="props.entry" />
      <div v-else class="editor-placeholder">输入词条并重新查询后，这里会显示释义与例句。</div>
    </div>

    <footer class="editor-card-footer">
      <button v-if="isEditing" class="btn btn-danger" type="button">删除</button>
      <div class="editor-card-footer-actions">
        <button class="btn btn-ghost" type="button" @click="resetDraft">重置</button>
        <button class="btn btn-primary" type="button">{{ primaryLabel }}</button>
      </div>
    </footer>
  </section>
</template>

<style scoped>
.editor-card {
  display: flex;
  flex: none;
  flex-direction: column;
  width: clamp(340px, 40%, 440px);
  min-height: 0;
  height: 100%;
  padding: 0;
  overflow: hidden;
}

.editor-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  flex: none;
  padding: 15px 16px 13px 18px;
  border-bottom: 1px solid var(--border-soft);
}

.editor-card-header h2 {
  font-size: 15px;
  font-weight: 650;
  letter-spacing: -0.015em;
  line-height: 1.35;
}

.editor-card-actions {
  display: flex;
  align-items: center;
  gap: 4px;
  flex: none;
  margin-left: auto;
}

.editor-nav-btn {
  display: grid;
  place-items: center;
  flex: none;
  width: 30px;
  height: 30px;
  border-radius: 5px;
  color: var(--text-muted);
  cursor: pointer;
  transition:
    background-color 140ms ease,
    color 140ms ease;
}

.editor-nav-btn:hover:not(:disabled) {
  background: var(--surface-hover);
  color: var(--text);
}

.editor-nav-btn:disabled {
  opacity: 0.35;
  cursor: not-allowed;
}

.editor-nav-btn svg {
  width: 16px;
  height: 16px;
}

.editor-nav-btn:hover:not(:disabled) svg {
  animation: editor-icon-pop 320ms ease-out;
}

.editor-card-body {
  display: flex;
  flex: 1;
  flex-direction: column;
  gap: 14px;
  min-height: 0;
  overflow-y: auto;
  padding: 16px 18px 20px;
}

.editor-card-footer {
  display: flex;
  align-items: center;
  gap: 8px;
  flex: none;
  padding: 12px 18px;
  border-top: 1px solid var(--border-soft);
  background: var(--surface-2);
}

.editor-card-footer-actions {
  display: flex;
  align-items: center;
  gap: 7px;
  margin-left: auto;
}

.source-controls {
  display: flex;
  align-items: center;
  gap: 7px;
}

.editor-placeholder {
  display: flex;
  align-items: center;
  justify-content: center;
  min-height: 150px;
  border: 1px dashed var(--border);
  border-radius: 6px;
  color: var(--text-muted);
  font-size: 12px;
  text-align: center;
}

@keyframes editor-icon-pop {
  0% {
    transform: scale(1);
  }
  40% {
    transform: scale(1.18);
  }
  70% {
    transform: scale(0.95);
  }
  100% {
    transform: scale(1);
  }
}
</style>
