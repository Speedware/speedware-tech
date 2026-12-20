<script setup>
import { reactive, ref } from 'vue';
import { resetSite } from '../data.js';
import { categoryIcon, categoryIcons } from '../catalog.js';
import AppIcon from '../components/AppIcon.vue';
import { api } from './api.js';
import { plural, useStatus } from './form.js';
import FormStatus from './FormStatus.vue';
import TranslateNote from './TranslateNote.vue';

const empty = { id: 0, name: '', text: '', icon: 'folder' };
const { error, notice, busy, run } = useStatus();
const categories = ref(null);
const counts = ref({});
const form = reactive({ ...empty });

async function load() {
  const [list, software] = await Promise.all([api('GET', 'categories'), api('GET', 'software')]);
  categories.value = list;
  counts.value = software.reduce((result, item) => ({ ...result, [item.category]: (result[item.category] ?? 0) + 1 }), {});
}

run(load);

async function save() {
  await run(async () => {
    await (form.id ? api('PUT', `categories/${form.id}`, form) : api('POST', 'categories', form));
    Object.assign(form, empty);
    resetSite();
    await load();
  }, 'Сохранено');
}

async function remove(category) {
  if (!confirm(`Удалить категорию «${category.name}»?`)) return;
  await run(async () => {
    await api('DELETE', `categories/${category.id}`);
    if (form.id === category.id) Object.assign(form, empty);
    resetSite();
    await load();
  }, 'Категория удалена');
}
</script>

<template>
  <div class="admin-title">
    <div class="form-name"><RouterLink class="form-back" to="/admin/software">← Софт</RouterLink><h1>Категории</h1></div>
  </div>
  <FormStatus :error="error" :notice="notice" />
  <div v-if="categories" class="form-grid">
    <ul v-if="categories.length" class="rows">
      <li v-for="category in categories" :key="category.id" class="row-item row-category" :class="{ editing: form.id === category.id }">
        <AppIcon class="row-icon" :paths="categoryIcon(category.icon)" />
        <button class="row-main" type="button" :aria-label="`Изменить категорию «${category.name}»`" @click="Object.assign(form, category)"><b>{{ category.name }}</b><small>{{ category.text }}</small></button>
        <span class="row-info">{{ plural(counts[category.slug] ?? 0, 'программа', 'программы', 'программ') }}</span>
        <button class="link-button link-danger" type="button" :disabled="busy" @click="remove(category)">Удалить</button>
      </li>
    </ul>
    <p v-else class="empty">Категорий пока нет. Добавьте первую.</p>
    <form class="panel form-side" @submit.prevent="save">
      <div class="panel-title"><h2>{{ form.id ? 'Изменить категорию' : 'Новая категория' }}</h2></div>
      <label class="field"><span>Название</span><input v-model="form.name" name="name" maxlength="60" required /></label>
      <label class="field"><span>Описание <small>необязательно</small></span><input v-model="form.text" name="text" maxlength="120" /></label>
      <div class="field">
        <span>Значок</span>
        <div class="icon-picker" role="group" aria-label="Значок">
          <button v-for="(icon, id) in categoryIcons" :key="id" type="button" :aria-label="icon[0]" :title="icon[0]" :aria-pressed="form.icon === id" @click="form.icon = id"><AppIcon :paths="icon[1]" /></button>
        </div>
      </div>
      <TranslateNote />
      <div class="admin-actions">
        <button class="btn btn-primary" type="submit" :disabled="busy">{{ form.id ? 'Сохранить' : 'Добавить' }}</button>
        <button v-if="form.id" class="btn" type="button" @click="Object.assign(form, empty)">Отмена</button>
      </div>
    </form>
  </div>
</template>
