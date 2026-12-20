<script setup>
import { onMounted, onUnmounted, ref } from 'vue';
import FormStatus from './FormStatus.vue';

const props = defineProps({
  title: { type: String, required: true },
  back: { type: Array, default: null },
  ready: Boolean,
  dirty: Boolean,
  busy: Boolean,
  notice: { type: String, default: '' },
  error: { type: String, default: '' },
});
const root = ref(null);

function onKey(event) {
  if (!(event.ctrlKey || event.metaKey) || event.code !== 'KeyS') return;
  event.preventDefault();
  if (props.ready && !props.busy) root.value.closest('form').requestSubmit();
}

onMounted(() => window.addEventListener('keydown', onKey));
onUnmounted(() => window.removeEventListener('keydown', onKey));
</script>

<template>
  <div ref="root" class="admin-title form-head">
    <div class="form-name">
      <RouterLink v-if="back" class="form-back" :to="back[0]">← {{ back[1] }}</RouterLink>
      <h1>{{ title }}</h1>
    </div>
    <div v-if="ready" class="admin-actions">
      <span class="form-state" :class="{ dirty }" role="status">{{ busy ? 'Сохраняем…' : dirty ? 'Есть несохранённые изменения' : notice }}</span>
      <slot />
      <button class="btn btn-primary" type="submit" title="Ctrl+S или ⌘S" :disabled="busy">Сохранить</button>
    </div>
  </div>
  <FormStatus :error="error" />
</template>
