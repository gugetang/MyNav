<template>
  <!-- 方形图标样式：方形圆角图标 + 下方标题 -->
  <a
    v-if="styleMode === 'square'"
    :href="site.url"
    target="_blank"
    rel="noopener noreferrer"
    :draggable="editable"
    :class="[
      'group relative flex flex-col items-center gap-2 rounded-2xl p-3 text-center transition hover:bg-white dark:hover:bg-neutral-800',
      dragOver ? 'ring-2 ring-neutral-400' : ''
    ]"
    @dragstart="$emit('dragstart', $event)"
    @dragend="$emit('dragend', $event)"
    @dragover="$emit('dragover', $event)"
    @drop="$emit('drop', $event)"
  >
    <SiteIcon :icon="site.icon" :title="site.title" size="lg" />
    <span class="w-full truncate text-sm font-medium">{{ site.title }}</span>
    <span
      v-if="site.description"
      class="w-full truncate text-xs text-neutral-400"
      :title="site.description"
    >
      {{ site.description }}
    </span>
    <span v-if="editable" class="absolute right-1 top-1 flex gap-1 opacity-0 transition group-hover:opacity-100">
      <button
        class="rounded-full bg-white px-2 py-0.5 text-xs shadow dark:bg-neutral-700"
        title="编辑"
        @click.prevent.stop="$emit('edit')"
      >
        编辑
      </button>
      <button
        class="rounded-full bg-white px-2 py-0.5 text-xs text-red-500 shadow dark:bg-neutral-700"
        title="删除"
        @click.prevent.stop="$emit('remove')"
      >
        删除
      </button>
    </span>
  </a>

  <!-- 长方形卡片样式：左侧图标 + 右侧标题/描述 -->
  <a
    v-else
    :href="site.url"
    target="_blank"
    rel="noopener noreferrer"
    :draggable="editable"
    :class="[
      'group relative flex items-center gap-3 rounded-2xl bg-white p-3 shadow-sm transition hover:shadow dark:bg-neutral-800',
      dragOver ? 'ring-2 ring-neutral-400' : ''
    ]"
    @dragstart="$emit('dragstart', $event)"
    @dragend="$emit('dragend', $event)"
    @dragover="$emit('dragover', $event)"
    @drop="$emit('drop', $event)"
  >
    <SiteIcon :icon="site.icon" :title="site.title" size="md" />
    <span class="min-w-0 flex-1">
      <span class="block truncate text-sm font-medium">{{ site.title }}</span>
      <span v-if="site.description" class="block truncate text-xs text-neutral-400">
        {{ site.description }}
      </span>
      <span v-else class="block truncate text-xs text-neutral-400">
        {{ hostOf(site.url) }}
      </span>
    </span>
    <span v-if="editable" class="flex shrink-0 gap-1 opacity-0 transition group-hover:opacity-100">
      <button
        class="rounded-full bg-neutral-100 px-2 py-0.5 text-xs dark:bg-neutral-700"
        title="编辑"
        @click.prevent.stop="$emit('edit')"
      >
        编辑
      </button>
      <button
        class="rounded-full bg-neutral-100 px-2 py-0.5 text-xs text-red-500 dark:bg-neutral-700"
        title="删除"
        @click.prevent.stop="$emit('remove')"
      >
        删除
      </button>
    </span>
  </a>
</template>

<script setup>
import SiteIcon from './SiteIcon.vue'

defineProps({
  site: { type: Object, required: true },
  styleMode: { type: String, default: 'square' },
  editable: { type: Boolean, default: false },
  dragOver: { type: Boolean, default: false }
})

defineEmits(['edit', 'remove', 'dragstart', 'dragend', 'dragover', 'drop'])

function hostOf(url) {
  try {
    return new URL(url).host
  } catch {
    return url || ''
  }
}
</script>
