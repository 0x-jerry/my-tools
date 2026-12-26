<script setup lang="ts">
import { computed, reactive } from 'vue'
import { parseDateKey, toDateKey } from '../utils/date'

export interface DatePickerProps {
  modelValue: string
  markedDates: readonly string[]
  placeholder?: string
}

export interface DatePickerEmits {
  "update:modelValue": [value: string]
}

interface CalendarCell {
  key: string
  date: string
  day: number
  label: string
  isMarked: boolean
  isSelected: boolean
  isToday: boolean
}

const props = withDefaults(defineProps<DatePickerProps>(), {
  placeholder: '全部日期',
})

const emit = defineEmits<DatePickerEmits>()

const weekdays = ['一', '二', '三', '四', '五', '六', '日'] as const
const todayKey = toDateKey(new Date())

const state = reactive({
  isOpen: false,
  viewYear: new Date().getFullYear(),
  viewMonth: new Date().getMonth(),
})

const selectedLabel = computed(() => props.modelValue || props.placeholder)
const monthLabel = computed(() => `${state.viewYear}年${state.viewMonth + 1}月`)

const cells = computed<CalendarCell[]>(() => {
  const marked = new Set(props.markedDates)
  const firstWeekday = (new Date(state.viewYear, state.viewMonth, 1).getDay() + 6) % 7
  const totalDays = new Date(state.viewYear, state.viewMonth + 1, 0).getDate()
  const result: CalendarCell[] = []

  for (let index = 0; index < firstWeekday; index++) {
    result.push({
      key: `blank-${index}`,
      date: '',
      day: 0,
      label: '',
      isMarked: false,
      isSelected: false,
      isToday: false,
    })
  }

  for (let day = 1; day <= totalDays; day++) {
    const date = toDateKey(new Date(state.viewYear, state.viewMonth, day))
    const isMarked = marked.has(date)
    result.push({
      key: date,
      date,
      day,
      label: isMarked ? `${date}，有新增词条` : date,
      isMarked,
      isSelected: date === props.modelValue,
      isToday: date === todayKey,
    })
  }

  return result
})

function togglePicker() {
  if (state.isOpen) {
    state.isOpen = false
    return
  }
  const base = parseDateKey(props.modelValue) ?? new Date()
  state.viewYear = base.getFullYear()
  state.viewMonth = base.getMonth()
  state.isOpen = true
}

function closePicker() {
  state.isOpen = false
}

function shiftMonth(delta: number) {
  const target = new Date(state.viewYear, state.viewMonth + delta, 1)
  state.viewYear = target.getFullYear()
  state.viewMonth = target.getMonth()
}

function selectDate(date: string) {
  emit('update:modelValue', date)
  state.isOpen = false
}

function clearDate() {
  emit('update:modelValue', '')
  state.isOpen = false
}

function selectToday() {
  emit('update:modelValue', todayKey)
  state.isOpen = false
}
</script>

<template>
  <div class="date-picker">
    <div class="date-control" :class="{ 'has-value': Boolean(props.modelValue), 'is-open': state.isOpen }">
      <button
        class="date-trigger"
        :class="{ 'is-active': props.modelValue, 'is-open': state.isOpen }"
        type="button"
        aria-haspopup="dialog"
        :aria-expanded="state.isOpen"
        @click="togglePicker"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <rect x="3.5" y="5" width="17" height="15" rx="2.5" />
          <path d="M8 3.5V6M16 3.5V6M3.5 9.5h17" />
        </svg>
        <span>{{ selectedLabel }}</span>
        <svg class="date-chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="m6 9 6 6 6-6" />
        </svg>
      </button>
      <button
        v-if="props.modelValue && !state.isOpen"
        class="date-clear"
        type="button"
        aria-label="清除日期"
        @click.stop="clearDate"
      >
        <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" aria-hidden="true">
          <path d="m6.5 6.5 11 11M17.5 6.5l-11 11" />
        </svg>
      </button>
    </div>

    <template v-if="state.isOpen">
      <div class="date-backdrop" aria-hidden="true" @click="closePicker"></div>
      <div class="date-popover" role="dialog" aria-label="按日期筛选词条">
        <div class="date-popover-header">
          <button class="date-nav" type="button" aria-label="上个月" @click="shiftMonth(-1)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="m14.5 6-6 6 6 6" />
            </svg>
          </button>
          <span class="date-month-label">{{ monthLabel }}</span>
          <button class="date-nav" type="button" aria-label="下个月" @click="shiftMonth(1)">
            <svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
              <path d="m9.5 6 6 6-6 6" />
            </svg>
          </button>
        </div>

        <div class="date-weekdays" aria-hidden="true">
          <span v-for="weekday in weekdays" :key="weekday">{{ weekday }}</span>
        </div>

        <div class="date-grid">
          <template v-for="cell in cells" :key="cell.key">
            <span v-if="!cell.day" class="date-cell is-blank" aria-hidden="true"></span>
            <button
              v-else
              class="date-cell"
              :class="{ 'is-selected': cell.isSelected, 'is-today': cell.isToday }"
              type="button"
              :aria-label="cell.label"
              :aria-pressed="cell.isSelected"
              @click="selectDate(cell.date)"
            >
              <span class="date-day">{{ cell.day }}</span>
              <span v-if="cell.isMarked" class="date-dot" aria-hidden="true"></span>
            </button>
          </template>
        </div>

        <div class="date-popover-footer">
          <button class="date-action" type="button" :disabled="!props.modelValue" @click="clearDate">清除日期</button>
          <button class="date-action date-action-primary" type="button" @click="selectToday">今天</button>
        </div>
      </div>
    </template>
  </div>
</template>
