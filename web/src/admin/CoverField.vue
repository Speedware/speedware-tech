<script setup>
import { ref } from 'vue';
import PostCover from '../components/PostCover.vue';
import { api } from './api.js';

const cover = defineModel({ type: String, required: true });
const emit = defineEmits(['error']);
const dragging = ref(false);
const busy = ref(false);

async function onPick(event) {
  const file = event.target.files[0];
  event.target.value = '';
  if (!file) return;
  const form = new FormData();
  form.append('image', file);
  busy.value = true;
  try {
    cover.value = (await api('POST', 'images', form)).url;
    emit('error', '');
  } catch (cause) {
    emit('error', cause.message);
  } finally {
    busy.value = false;
  }
}
</script>

<template>
  <div class="field">
    <span>Обложка <small>лучше 1600×900</small></span>
    <div class="cover-field">
      <PostCover :src="cover" />
      <div class="cover-actions">
        <label class="drop" :class="{ dragging }" @dragenter="dragging = true" @dragover="dragging = true" @dragleave="dragging = false" @drop="dragging = false"><input type="file" name="cover" aria-label="Обложка" accept="image/png,image/jpeg,image/webp,image/gif" :disabled="busy" @change="onPick" /><span>{{ busy ? 'Загружаем…' : cover ? 'Заменить картинку' : 'Выберите картинку или перетащите сюда' }}</span></label>
        <button v-if="cover" class="link-button link-danger" type="button" @click="cover = ''">Убрать обложку</button>
      </div>
    </div>
  </div>
</template>
