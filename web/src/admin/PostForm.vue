<script setup>
import { reactive, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { resetSite } from '../data.js';
import { api } from './api.js';
import { useStatus, useUnsaved } from './form.js';
import CoverField from './CoverField.vue';
import FormHead from './FormHead.vue';
import MarkdownEditor from './MarkdownEditor.vue';
import TranslateNote from './TranslateNote.vue';

const route = useRoute();
const router = useRouter();
const id = route.params.id === 'new' ? null : Number(route.params.id);
const post = reactive({ slug: '', title: '', excerpt: '', body: '', cover: '', published: false });
const ready = ref(!id);
const { error, notice, busy, run } = useStatus();
const { dirty, reset } = useUnsaved(post);

if (id) {
  run(async () => {
    Object.assign(post, await api('GET', `posts/${id}`));
    ready.value = true;
    await reset();
  }, route.query.created ? 'Статья создана' : '');
} else {
  reset();
}

async function save() {
  const saved = await run(() => (id ? api('PUT', `posts/${id}`, post) : api('POST', 'posts', post)), 'Сохранено');
  if (!saved) return;
  resetSite();
  if (!id) {
    dirty.value = false;
    router.replace({ path: `/admin/posts/${saved.id}`, query: { created: 1 } });
    return;
  }
  Object.assign(post, saved);
  await reset();
}

async function remove() {
  if (!confirm(`Удалить статью «${post.title}»? Вернуть её не получится.`)) return;
  if (!await run(() => api('DELETE', `posts/${id}`))) return;
  resetSite();
  dirty.value = false;
  router.push('/admin/posts');
}
</script>

<template>
  <form @submit.prevent="save">
    <FormHead :title="id ? 'Статья' : 'Новая статья'" :back="['/admin/posts', 'Статьи']" :ready="ready" :dirty="dirty" :busy="busy" :notice="notice" :error="error">
      <a v-if="id" class="btn" :href="`/blog/${post.slug}`" target="_blank">Открыть ↗</a>
    </FormHead>
    <div v-if="ready" class="form-grid">
      <div class="form-main">
        <input v-model="post.title" class="title-input" name="title" maxlength="200" aria-label="Заголовок" placeholder="Заголовок статьи" />
        <MarkdownEditor v-model="post.body" @error="error = $event" />
      </div>
      <aside class="panel form-side">
        <label class="switch"><input v-model="post.published" type="checkbox" name="published" /><i></i>{{ post.published ? 'На сайте' : 'Черновик' }}</label>
        <CoverField v-model="post.cover" @error="error = $event" />
        <label class="field"><span>Краткое описание <small>{{ post.excerpt.length }} / 400</small></span><textarea v-model="post.excerpt" name="excerpt" rows="4" maxlength="400"></textarea></label>
        <label class="field"><span>Адрес <small>/blog/…</small></span><input v-model="post.slug" name="slug" maxlength="80" placeholder="соберётся из заголовка" /></label>
        <TranslateNote />
        <button v-if="id" class="link-button link-danger" type="button" @click="remove">Удалить статью</button>
      </aside>
    </div>
  </form>
</template>
