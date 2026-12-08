<template>
  <span
    :class="[
      'inline-flex items-center justify-center overflow-hidden rounded-xl bg-neutral-200 text-neutral-600 dark:bg-neutral-700 dark:text-neutral-300',
      sizeClass
    ]"
  >
    <img
      v-if="isImage"
      :src="icon"
      :alt="title"
      class="h-full w-full object-contain"
      draggable="false"
      @error="imgFailed = true"
    />
    <span v-else class="font-semibold leading-none" :class="charClass">{{
      displayChar
    }}</span>
  </span>
</template>

<script setup>
import { computed, ref } from 'vue'

const props = defineProps({
  icon: { type: String, default: '' },
  title: { type: String, default: '' },
  size: { type: String, default: 'md' } // sm | md | lg
})

const imgFailed = ref(false)

const isImage = computed(() => {
  if (imgFailed.value) return false
  const icon = (props.icon || '').trim()
  return icon.startsWith('http://') || icon.startsWith('https://') || icon.startsWith('/')
})

const displayChar = computed(() => {
  const icon = (props.icon || '').trim()
  if (icon && !isImage.value) return icon
  const t = (props.title || '').trim()
  return t ? t.charAt(0).toUpperCase() : '?'
})

const sizeClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'h-8 w-8'
    case 'lg':
      return 'h-16 w-16'
    default:
      return 'h-12 w-12'
  }
})

const charClass = computed(() => {
  switch (props.size) {
    case 'sm':
      return 'text-base'
    case 'lg':
      return 'text-3xl'
    default:
      return 'text-xl'
  }
})
</script>
