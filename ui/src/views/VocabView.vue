<script setup lang="ts">
import { computed, reactive } from 'vue'
import CustomSelect from '../components/CustomSelect.vue'
import DatePicker from '../components/DatePicker.vue'
import VocabEditorCard from '../components/VocabEditorCard.vue'
import type { VocabEntryDetail } from '../data/vocab'
import { currentEntry, entries } from '../data/vocab'

const DEFAULT_PAGE_SIZE = 10
const pageSizeOptions = [10, 20, 50].map((size) => ({ value: String(size), label: `${size} 条` }))

const state = reactive({
  searchQuery: '',
  selectedDate: '',
  page: 1,
  pageSize: DEFAULT_PAGE_SIZE,
  selectedId: currentEntry.term,
  editorMode: 'edit' as 'edit' | 'create',
})

const markedDates = computed(() => [...new Set(entries.map((entry) => entry.addedAt))])

const filteredEntries = computed(() => {
  const query = state.searchQuery.trim().toLowerCase()
  return entries.filter((entry) => {
    if (state.selectedDate && entry.addedAt !== state.selectedDate) return false
    if (!query) return true
    return [entry.term, entry.phonetic, entry.meaning].some((field) =>
      field.toLowerCase().includes(query),
    )
  })
})

const totalPages = computed(() =>
  Math.max(1, Math.ceil(filteredEntries.value.length / state.pageSize)),
)

const pagedEntries = computed(() => {
  const start = (state.page - 1) * state.pageSize
  return filteredEntries.value.slice(start, start + state.pageSize)
})

const pageNumbers = computed(() =>
  Array.from({ length: totalPages.value }, (_, index) => index + 1),
)

const pageSummary = computed(() => {
  const total = filteredEntries.value.length
  if (total === 0) return '共 0 条'
  const start = (state.page - 1) * state.pageSize + 1
  const end = Math.min(total, state.page * state.pageSize)
  return `第 ${start}-${end} 条，共 ${total} 条`
})

const countLabel = computed(() => {
  const total = entries.length
  const matched = filteredEntries.value.length
  const isFiltering = Boolean(state.selectedDate || state.searchQuery.trim())
  return isFiltering ? `${matched} / ${total} 条词条` : `${total} 条词条`
})

const selectedEntry = computed(
  () => entries.find((entry) => entry.id === state.selectedId) ?? entries[0],
)

const selectedDetail = computed<VocabEntryDetail>(() => {
  const entry = selectedEntry.value
  if (entry.term === currentEntry.term) return currentEntry
  return {
    term: entry.term,
    phonetic: entry.phonetic,
    source: entry.source,
    audioUrl: `https://api.dictionaryapi.dev/media/pronunciations/en/${entry.id}-us.mp3`,
    definitions: [{ partOfSpeech: '释义', meaning: entry.meaning }],
    examples: [],
  }
})

const navigationEntries = computed(() => {
  const visible = filteredEntries.value
  const hasSelected = visible.some((entry) => entry.id === state.selectedId)
  return hasSelected ? visible : entries
})

const selectedIndex = computed(() =>
  navigationEntries.value.findIndex((entry) => entry.id === state.selectedId),
)

const canGoPrevious = computed(() => selectedIndex.value > 0)
const canGoNext = computed(
  () => selectedIndex.value >= 0 && selectedIndex.value < navigationEntries.value.length - 1,
)

function resetPage() {
  state.page = 1
}

function updateSearch(event: Event) {
  const target = event.target
  if (!(target instanceof HTMLInputElement)) return
  state.searchQuery = target.value
  resetPage()
}

function selectDate(value: string) {
  state.selectedDate = value
  resetPage()
}

function goToPage(page: number) {
  state.page = Math.min(Math.max(page, 1), totalPages.value)
}

function changePageSize(value: string) {
  const size = Number(value)
  if (!Number.isFinite(size) || size <= 0) return
  state.pageSize = size
  state.page = 1
}

function openEdit(id: string) {
  state.selectedId = id
  state.editorMode = 'edit'
}

function openCreate() {
  state.editorMode = 'create'
}

function switchEntry(offset: number) {
  const target = navigationEntries.value[selectedIndex.value + offset]
  if (!target) return
  state.selectedId = target.id
  const filteredIndex = filteredEntries.value.findIndex((entry) => entry.id === target.id)
  if (filteredIndex >= 0) {
    state.page = Math.floor(filteredIndex / state.pageSize) + 1
  }
}

function goPrevious() {
  switchEntry(-1)
}

function goNext() {
  switchEntry(1)
}

function ariaCurrentPage(page: number): 'page' | undefined {
  return page === state.page ? 'page' : undefined
}
</script>

<template>
  <div class="page vocab-page">
    <div class="page-header">
      <div>
        <h1>生词本</h1>
        <p class="page-subtitle">输入单词或生僻字，查询读音、释义和例句，确认后保存到本机。</p>
      </div>
      <span class="pill-button">
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M5 4.5h11a2 2 0 0 1 2 2v13H7a2 2 0 0 1-2-2v-13Z" />
          <path d="M5 16.5h13M9 8.5h5" />
        </svg>
        {{ countLabel }}
      </span>
    </div>

    <div class="page-stack">
      <section class="card vocab-card" id="entries" aria-labelledby="entries-title">
        <div class="card-header card-header-row">
          <div>
            <h2 id="entries-title">词条库</h2>
          </div>
          <div class="card-actions vocab-toolbar">
            <label class="search-inline">
              <span class="sr-only">搜索词条</span>
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round">
                <circle cx="11" cy="11" r="6.5" />
                <path d="m16.2 16.2 4.1 4.1" />
              </svg>
              <input
                type="search"
                placeholder="搜索词、读音或释义"
                :value="state.searchQuery"
                @input="updateSearch"
              />
            </label>
            <DatePicker
              :model-value="state.selectedDate"
              :marked-dates="markedDates"
              @update:model-value="selectDate"
            />
            <button class="btn btn-secondary" type="button" @click="openCreate">
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
                <path d="M12 5v14M5 12h14" />
              </svg>
              新增
            </button>
          </div>
        </div>

        <div v-if="pagedEntries.length" class="entry-list">
          <button
            v-for="entry in pagedEntries"
            :key="entry.id"
            class="entry-row"
            :class="{ 'is-selected': entry.id === state.selectedId }"
            type="button"
            :aria-current="entry.id === state.selectedId ? 'true' : undefined"
            @click="openEdit(entry.id)"
          >
            <span class="entry-term">{{ entry.term }}</span>
            <span class="entry-phonetic">{{ entry.phonetic }}</span>
            <span class="entry-meaning">{{ entry.meaning }}</span>
          </button>
        </div>
        <div v-else class="entry-empty">没有符合条件的词条，试试其他日期或关键词。</div>

        <footer class="pagination">
          <div class="pagination-meta">
            <span class="pagination-info">{{ pageSummary }}</span>
            <div class="page-size">
              <span>每页</span>
              <CustomSelect
                class="page-size-select"
                :model-value="String(state.pageSize)"
                :options="pageSizeOptions"
                aria-label="每页条数"
                placement="top"
                @update:model-value="changePageSize"
              />
            </div>
          </div>
          <div class="pagination-controls" aria-label="词条分页">
            <button
              class="pagination-btn"
              type="button"
              aria-label="上一页"
              :disabled="state.page === 1"
              @click="goToPage(state.page - 1)"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="m14.5 6-6 6 6 6" />
              </svg>
            </button>
            <button
              v-for="page in pageNumbers"
              :key="page"
              class="pagination-page"
              :class="{ 'is-current': page === state.page }"
              type="button"
              :aria-current="ariaCurrentPage(page)"
              @click="goToPage(page)"
            >
              {{ page }}
            </button>
            <button
              class="pagination-btn"
              type="button"
              aria-label="下一页"
              :disabled="state.page === totalPages"
              @click="goToPage(state.page + 1)"
            >
              <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
                <path d="m9.5 6 6 6-6 6" />
              </svg>
            </button>
          </div>
        </footer>
      </section>

      <VocabEditorCard
        :mode="state.editorMode"
        :entry="selectedDetail"
        :can-go-previous="canGoPrevious"
        :can-go-next="canGoNext"
        @previous="goPrevious"
        @next="goNext"
      />
    </div>
  </div>
</template>
