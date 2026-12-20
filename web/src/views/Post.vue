<script setup>
import { onMounted, onUnmounted, ref } from 'vue';
import { formatDate, language, localize, t } from '../i18n.js';
import { addCopyButton } from '../copy.js';
import { data } from '../data.js';
import PostCover from '../components/PostCover.vue';
import NotFound from './NotFound.vue';

const post = data.post;
const source = post?.translated ? undefined : 'ru';
const prose = ref(null);
const active = ref('');
let observer;

onMounted(() => {
  if (!post) return;
  prose.value.querySelectorAll('pre').forEach(addCopyButton);
  observer = new IntersectionObserver((entries) => {
    const visible = entries.find((entry) => entry.isIntersecting);
    if (visible) active.value = visible.target.id;
  }, { rootMargin: '-80px 0px -65% 0px' });
  prose.value.querySelectorAll('h2[id]').forEach((heading) => observer.observe(heading));
});
onUnmounted(() => observer?.disconnect());
</script>

<template>
  <NotFound v-if="!post" />
  <main v-else class="article-page">
    <header class="article-head">
      <div class="article-intro">
        <RouterLink class="article-back" :to="localize('/blog')">← {{ t('post.back') }}</RouterLink>
        <h1 :lang="source">{{ post.title }}</h1>
        <div class="post-meta">
          <time v-if="post.publishedAt" :datetime="post.publishedAt">{{ formatDate(post.publishedAt) }}</time>
          <span v-else class="badge badge-restart">{{ t('post.draft') }}</span>
          <span>{{ t('post.minutes', { n: post.minutes }) }}</span>
          <RouterLink v-if="post.id" class="accent" :to="`/admin/posts/${post.id}`">{{ t('post.edit') }}</RouterLink>
        </div>
      </div>
      <PostCover v-if="post.cover" :src="post.cover" />
    </header>
    <p v-if="language().id !== 'ru'" class="article-note">{{ t(post.translated ? 'post.translated' : 'post.russian') }}</p>
    <div class="article-layout">
      <nav v-if="post.toc?.length > 1" class="toc" :aria-label="t('post.toc')">
        <span class="toc-title">{{ t('post.toc') }}</span>
        <RouterLink v-for="item in post.toc" :key="item.id" :to="{ hash: `#${item.id}` }" :class="{ active: active === item.id }">{{ item.text }}</RouterLink>
      </nav>
      <article ref="prose" class="prose" :lang="source" v-html="post.html"></article>
    </div>
  </main>
</template>
