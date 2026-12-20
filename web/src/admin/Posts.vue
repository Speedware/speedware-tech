<script setup>
import { computed, ref } from 'vue';
import { formatDate } from '../i18n.js';
import PostCover from '../components/PostCover.vue';
import { api } from './api.js';
import { matches, useStatus } from './form.js';
import FormStatus from './FormStatus.vue';
import ListTools from './ListTools.vue';

const { error, run } = useStatus();
const posts = ref(null);
const query = ref('');
const filter = ref('all');
run(async () => { posts.value = await api('GET', 'posts'); });

const groups = { all: () => true, published: (post) => post.published, draft: (post) => !post.published };
const names = { all: 'Все', published: 'На сайте', draft: 'Черновики' };
const filters = computed(() => Object.keys(groups).map((id) => ({ id, name: names[id], count: posts.value.filter(groups[id]).length })));
const found = computed(() => posts.value.filter((post) => groups[filter.value](post) && matches(query.value, post.title, post.slug)));
</script>

<template>
  <div class="admin-title"><h1>Статьи</h1><RouterLink class="btn btn-primary" to="/admin/posts/new">Новая статья</RouterLink></div>
  <FormStatus :error="error" />
  <template v-if="posts?.length">
    <ListTools v-model:query="query" v-model:filter="filter" :filters="filters" label="Поиск по статьям" />
    <ul v-if="found.length" class="rows">
      <li v-for="post in found" :key="post.id" class="row-item">
        <RouterLink class="row-main row-post" :to="`/admin/posts/${post.id}`"><PostCover :src="post.cover" /><span><b>{{ post.title }}</b><small>/blog/{{ post.slug }}</small></span></RouterLink>
        <span v-if="post.published" class="row-info">{{ formatDate(post.publishedAt) }}</span>
        <span v-else class="badge badge-restart">Черновик</span>
        <a class="row-link" :href="`/blog/${post.slug}`" target="_blank">Открыть ↗</a>
      </li>
    </ul>
    <p v-else class="empty">Ничего не нашлось</p>
  </template>
  <p v-else-if="posts" class="empty">Статей пока нет. Создайте первую.</p>
</template>
