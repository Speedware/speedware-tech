<script setup>
import { computed, reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { formatSize } from '../i18n.js';
import { resetSite } from '../data.js';
import { softwareProducts } from '../catalog.js';
import { api, session, upload } from './api.js';
import { useStatus, useUnsaved } from './form.js';
import FormHead from './FormHead.vue';
import TranslateNote from './TranslateNote.vue';

const route = useRoute();
const router = useRouter();
const id = route.params.id === 'new' ? null : Number(route.params.id);
const categories = ref([]);
const item = reactive({ name: '', category: '', version: '', platform: '', url: '', description: '', published: true, fileName: '', fileSize: 0 });
const picked = reactive({ file: null, remove: false });
const ready = ref(false);
const dragging = ref(false);
const progress = ref(null);
const title = ref('Новая программа');
const { error, busy, run } = useStatus();
const { dirty, reset } = useUnsaved([item, picked]);
const dropText = computed(() => {
  if (picked.file) return `${picked.file.name} · ${formatSize(picked.file.size)}`;
  return item.fileName ? 'Выберите новый файл, чтобы заменить текущий' : 'Выберите файл или перетащите его сюда';
});

run(async () => {
  const [list, saved] = await Promise.all([api('GET', 'categories'), id && api('GET', `software/${id}`)]);
  categories.value = [...list.map(({ slug, name }) => ({ id: slug, name })), ...softwareProducts];
  if (saved) {
    Object.assign(item, saved);
    title.value = saved.name;
  } else {
    item.category = categories.value.find((option) => option.id === route.query.category)?.id ?? list[0]?.slug ?? '';
  }
  ready.value = true;
  await reset();
});

async function save() {
  const saved = await run(async () => {
    if (picked.file?.size > session.maxUploadMb * 1024 ** 2) throw new Error(`Файл больше ${session.maxUploadMb} МБ`);
    const form = new FormData();
    ['name', 'category', 'description', 'version', 'platform', 'url', 'published'].forEach((key) => form.append(key, item[key]));
    form.append('remove_file', picked.remove);
    if (picked.file) form.append('file', picked.file);
    try {
      return await upload(id ? 'PUT' : 'POST', id ? `software/${id}` : 'software', form, (share) => { progress.value = picked.file ? share : null; });
    } finally {
      progress.value = null;
    }
  });
  if (!saved) return;
  resetSite();
  dirty.value = false;
  router.push('/admin/software');
}

async function remove() {
  if (!confirm(`Удалить «${title.value}»${item.fileName ? ' вместе с файлом' : ''}? Вернуть не получится.`)) return;
  if (!await run(() => api('DELETE', `software/${id}`))) return;
  resetSite();
  dirty.value = false;
  router.push('/admin/software');
}
</script>

<template>
  <form @submit.prevent="save">
    <FormHead :title="title" :back="['/admin/software', 'Софт']" :ready="ready" :dirty="dirty" :busy="busy" :error="error" />
    <div v-if="ready" class="form-grid">
      <div class="panel form-main">
        <label class="field"><span>Название</span><input v-model="item.name" name="name" maxlength="120" required /></label>
        <label class="field"><span>Описание <small>{{ item.description.length }} / 500</small></span><textarea v-model="item.description" name="description" rows="4" maxlength="500"></textarea></label>
        <div class="field">
          <span>Файл <small>до {{ session.maxUploadMb }} МБ</small></span>
          <div v-if="item.fileName" class="file-current"><span>{{ item.fileName }} · {{ formatSize(item.fileSize) }}</span><label><input v-model="picked.remove" type="checkbox" name="remove_file" :disabled="Boolean(picked.file)" /> Удалить файл</label></div>
          <label class="drop" :class="{ dragging }" @dragenter="dragging = true" @dragover="dragging = true" @dragleave="dragging = false" @drop="dragging = false"><input type="file" name="file" @change="picked.file = $event.target.files[0] ?? null" /><span>{{ dropText }}</span></label>
          <div v-if="progress !== null" class="progress" role="progressbar" :aria-valuenow="Math.floor(progress * 100)" aria-valuemin="0" aria-valuemax="100"><i :style="{ transform: `scaleX(${progress})` }"></i><span>{{ Math.floor(progress * 100) }}%</span></div>
        </div>
        <label class="field"><span>Сайт разработчика <small>обязателен, если нет файла</small></span><input v-model="item.url" name="url" type="url" maxlength="500" placeholder="https://" /></label>
      </div>
      <aside class="panel form-side">
        <label class="switch"><input v-model="item.published" type="checkbox" name="published" /><i></i>{{ item.published ? 'На сайте' : 'Скрыта' }}</label>
        <label class="field"><span>Категория</span>
          <select v-model="item.category" name="category" required><option v-for="option in categories" :key="option.id" :value="option.id">{{ option.name }}</option></select>
        </label>
        <label class="field"><span>Версия</span><input v-model="item.version" name="version" maxlength="40" /></label>
        <label class="field"><span>Платформа</span><input v-model="item.platform" name="platform" maxlength="80" placeholder="Windows, macOS" /></label>
        <TranslateNote />
        <button v-if="id" class="link-button link-danger" type="button" @click="remove">Удалить программу</button>
      </aside>
    </div>
  </form>
</template>
