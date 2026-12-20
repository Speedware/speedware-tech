<script setup>
import { computed, ref } from 'vue';
import { formatDate } from '../i18n.js';
import { api } from './api.js';
import { plural, translationState, useStatus, useTranslation } from './form.js';
import FormStatus from './FormStatus.vue';

const { error, run } = useStatus();
const content = ref(null);
const translation = useTranslation();

run(async () => {
  const [posts, software] = await Promise.all(['posts', 'software'].map((path) => api('GET', path)));
  content.value = { posts, software };
});

const cards = computed(() => {
  const { posts, software } = content.value;
  const drafts = posts.filter((post) => !post.published).length;
  const hidden = software.filter((item) => !item.published).length;
  return [
    { to: '/admin/posts', name: 'Статьи', value: posts.length - drafts, text: drafts ? `Ещё ${plural(drafts, 'черновик', 'черновика', 'черновиков')}` : 'Черновиков нет' },
    { to: '/admin/software', name: 'Программы', value: software.length - hidden, text: hidden ? `Ещё ${plural(hidden, 'скрытая', 'скрытые', 'скрытых')}` : 'Все показаны на сайте' },
    { to: '/admin/software', name: 'Скачивания', value: software.reduce((sum, item) => sum + item.downloads, 0), text: 'За всё время' },
    { to: '/admin/settings', name: 'Перевод', ...translationState(translation.value) },
  ];
});
const popular = computed(() => content.value.software.filter((item) => item.downloads).sort((a, b) => b.downloads - a.downloads).slice(0, 5));
</script>

<template>
  <div class="admin-title">
    <h1>Обзор</h1>
    <div class="admin-actions">
      <RouterLink class="btn" to="/admin/software/new">Добавить программу</RouterLink>
      <RouterLink class="btn btn-primary" to="/admin/posts/new">Новая статья</RouterLink>
    </div>
  </div>
  <FormStatus :error="error" />
  <template v-if="content">
    <div class="stats">
      <RouterLink v-for="card in cards" :key="card.name" class="stat" :class="{ 'stat-word': typeof card.value === 'string' }" :to="card.to">
        <span class="stat-name">{{ card.name }}</span>
        <b>{{ card.value }}</b>
        <small>{{ card.text }}</small>
      </RouterLink>
    </div>
    <div class="overview-lists">
      <section>
        <h2>Последние статьи</h2>
        <ul v-if="content.posts.length" class="rows">
          <li v-for="post in content.posts.slice(0, 5)" :key="post.id" class="row-item">
            <RouterLink class="row-main" :to="`/admin/posts/${post.id}`"><b>{{ post.title }}</b></RouterLink>
            <span v-if="post.published" class="row-info">{{ formatDate(post.publishedAt) }}</span>
            <span v-else class="badge badge-restart">Черновик</span>
          </li>
        </ul>
        <p v-else class="empty">Статей пока нет</p>
      </section>
      <section>
        <h2>Чаще всего скачивают</h2>
        <ul v-if="popular.length" class="rows">
          <li v-for="item in popular" :key="item.id" class="row-item">
            <RouterLink class="row-main" :to="`/admin/software/${item.id}`"><b>{{ item.name }} {{ item.version }}</b></RouterLink>
            <span class="row-info">{{ item.downloads }}</span>
          </li>
        </ul>
        <p v-else class="empty">Скачиваний пока нет</p>
      </section>
    </div>
  </template>
</template>
