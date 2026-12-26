<script setup lang="ts">
import { computed, reactive } from 'vue'

export interface SelectOption {
  value: string
  label: string
}

export interface CustomSelectProps {
  modelValue: string
  options: readonly SelectOption[]
  ariaLabel?: string
  placement?: 'bottom' | 'top'
}

export interface CustomSelectEmits {
  "update:modelValue": [value: string]
}

const props = withDefaults(defineProps<CustomSelectProps>(), {
  ariaLabel: '请选择',
  placement: 'bottom',
})

const emit = defineEmits<CustomSelectEmits>()

const state = reactive({
  isOpen: false,
})

const selectedOption = computed(
  () => props.options.find((option) => option.value === props.modelValue) ?? props.options[0],
)

const selectedLabel = computed(() => selectedOption.value?.label ?? '请选择')

function toggle() {
  state.isOpen = !state.isOpen
}

function close() {
  state.isOpen = false
}

function select(option: SelectOption) {
  emit('update:modelValue', option.value)
  state.isOpen = false
}
</script>

<template>
  <div class="custom-select" @keydown.esc="close">
    <button
      class="select-trigger"
      :class="{ 'is-open': state.isOpen }"
      type="button"
      aria-haspopup="listbox"
      :aria-label="props.ariaLabel"
      :aria-expanded="state.isOpen"
      @click="toggle"
    >
      <span class="select-trigger-label">{{ selectedLabel }}</span>
      <svg class="select-chevron" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <path d="m6 9 6 6 6-6" />
      </svg>
    </button>

    <template v-if="state.isOpen">
      <div class="select-backdrop" aria-hidden="true" @click="close"></div>
      <div class="select-menu" :class="{ 'is-top': props.placement === 'top' }" role="listbox" :aria-label="props.ariaLabel">
        <button
          v-for="option in props.options"
          :key="option.value"
          class="select-option"
          :class="{ 'is-selected': option.value === props.modelValue }"
          type="button"
          role="option"
          :aria-selected="option.value === props.modelValue"
          @click="select(option)"
        >
          <span>{{ option.label }}</span>
          <svg v-if="option.value === props.modelValue" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
            <path d="m5 12.5 4.5 4.5L19 7" />
          </svg>
        </button>
      </div>
    </template>
  </div>
</template>

<style scoped>
.custom-select {
  position: relative;
  flex: 1;
  min-width: 0;
}

.select-trigger {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  height: 36px;
  padding: 0 10px;
  border: 1px solid var(--border);
  border-radius: 5px;
  background: var(--surface);
  color: var(--text);
  font-size: 12.5px;
  text-align: left;
  cursor: pointer;
  transition:
    border-color 140ms ease,
    box-shadow 140ms ease;
}

.select-trigger:hover {
  border-color: var(--border-strong);
}

.select-trigger:focus-visible {
  outline: none;
  border-color: var(--accent);
  box-shadow: 0 0 0 2px color-mix(in srgb, var(--accent) 16%, transparent);
}

.select-trigger-label {
  min-width: 0;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.select-trigger svg {
  flex: none;
  width: 14px;
  height: 14px;
  color: var(--text-muted);
  transition: transform 140ms ease;
}

.select-trigger.is-open svg {
  transform: rotate(180deg);
}

.select-trigger:not(.is-open):hover svg {
  animation: select-icon-pop 320ms ease-out;
}

.select-backdrop {
  position: fixed;
  inset: 0;
  z-index: 40;
}

.select-menu {
  position: absolute;
  top: calc(100% + 5px);
  right: 0;
  left: 0;
  z-index: 41;
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 4px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--surface);
  box-shadow: var(--shadow-raised);
}

.select-menu.is-top {
  top: auto;
  bottom: calc(100% + 5px);
}

.select-option {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  width: 100%;
  height: 30px;
  padding: 0 8px;
  border-radius: 4px;
  color: var(--text);
  font-size: 12px;
  text-align: left;
  cursor: pointer;
  transition: background-color 120ms ease;
}

.select-option:hover {
  background: color-mix(in srgb, var(--accent) 10%, transparent);
}

.select-option.is-selected {
  color: var(--accent);
  font-weight: 600;
}

.select-option svg {
  flex: none;
  width: 13px;
  height: 13px;
  color: var(--accent);
}

.select-option:hover svg {
  animation: select-icon-pop 320ms ease-out;
}

@keyframes select-icon-pop {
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
