<script setup>
import { computed, ref } from 'vue';
import { formatSize } from '../i18n.js';
import { softwareProducts } from '../catalog.js';
import { api } from './api.js';
import { matches, plural, useStatus } from './form.js';
import FormStatus from './FormStatus.vue';
import ListTools from './ListTools.vue';

const { error, run } = useStatus();
const items = ref(null);
const categories = ref([]);
const query = ref('');
const filter = ref('all');
run(async () => { [categories.value, items.value] = await Promise.all([api('GET', 'categories'), api('GET', 'software')]); });

const sections = computed(() => [...categories.value.map(({ slug, name }) => ({ id: slug, name })), ...softwareProducts.map(({ id, short }) => ({ id, name: short }))]);
const names = computed(() => Object.fromEntries(sections.value.map(({ id, name }) => [id, name])));
const filters = computed(() => [
  { id: 'all', name: 'Все', count: items.value.length },
  ...sections.value.map(({ id, name }) => ({ id, name, count: items.value.filter((item) => item.category === id).length })),
]);
const found = computed(() => items.value.filter((item) => ['all', item.category].includes(filter.value) && matches(query.value, item.name, item.fileName, item.platform)));
const target = computed(() => ({ path: '/admin/software/new', query: filter.value === 'all' ? {} : { category: filter.value } }));
</script>

<template>
  <div class="admin-title"><h1>Софт</h1><div class="admin-actions"><RouterLink class="btn" to="/admin/software/categories">Категории</RouterLink><RouterLink class="btn btn-primary" :to="target">Добавить программу</RouterLink></div></div>
  <FormStatus :error="error" />
  <template v-if="items?.length">
    <ListTools v-model:query="query" v-model:filter="filter" :filters="filters" label="Поиск по программам" />
    <ul v-if="found.length" class="rows">
      <li v-for="item in found" :key="item.id" class="row-item">
        <RouterLink class="row-main" :to="`/admin/software/${item.id}`"><b>{{ item.name }} {{ item.version }}</b><small>{{ names[item.category] }} · {{ item.fileName ? `${item.fileName} · ${formatSize(item.fileSize)}` : item.url }}</small></RouterLink>
        <span v-if="!item.published" class="badge badge-restart">Скрыта</span>
        <span v-if="item.fileName" class="row-info">{{ plural(item.downloads, 'скачивание', 'скачивания', 'скачиваний') }}</span>
      </li>
    </ul>
    <p v-else class="empty">{{ query ? 'Ничего не нашлось' : 'В этой категории пока пусто' }}</p>
  </template>
  <p v-else-if="items" class="empty">Программ пока нет. Добавьте первую.</p>
</template>
