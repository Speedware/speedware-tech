<script setup>
import { language, t } from '../i18n.js';
import { data } from '../data.js';
import PostCard from '../components/PostCard.vue';
</script>

<template>
  <main>
    <div class="page-head">
      <span class="eyebrow">{{ t('nav.blog') }}</span>
      <h1>{{ t('blogPage.title') }}</h1>
      <p>{{ t('blogPage.lead') }}</p>
      <p v-if="language().id !== 'ru' && data.posts.some((post) => !post.translated)" class="article-note">{{ t('post.russian') }}</p>
    </div>
    <section class="section section-alt section-group section-fill">
      <div v-if="data.posts.length" class="posts-grid"><PostCard v-for="post in data.posts" :key="post.slug" :post="post" /></div>
      <p v-else class="empty">{{ t('nav.noPosts') }}</p>
    </section>
  </main>
</template>
