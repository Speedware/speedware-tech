<script setup>
import { formatDate, localize, t } from '../i18n.js';
import PostCover from './PostCover.vue';

defineProps({ post: { type: Object, required: true } });
</script>

<template>
  <RouterLink class="post-card" :to="localize(`/blog/${post.slug}`)">
    <PostCover :src="post.cover" />
    <div class="post-card-body">
      <span class="post-meta"><time :datetime="post.publishedAt">{{ formatDate(post.publishedAt) }}</time><span>{{ t('post.minutes', { n: post.minutes }) }}</span></span>
      <h3 :lang="post.translated ? undefined : 'ru'">{{ post.title }}</h3>
      <p :lang="post.translated ? undefined : 'ru'">{{ post.excerpt }}</p>
      <span class="post-more">{{ t('blogPage.read') }} →</span>
    </div>
  </RouterLink>
</template>
