<script setup>
import { reactive } from 'vue';
import { useRoute, useRouter } from 'vue-router';
import { api, session } from './api.js';
import { useStatus } from './form.js';
import BrandLogo from '../components/BrandLogo.vue';
import FormStatus from './FormStatus.vue';

const route = useRoute();
const router = useRouter();
const { error, busy, run } = useStatus();
const form = reactive({ login: '', password: '' });

async function submit() {
  const me = await run(async () => {
    await api('POST', 'login', form);
    return api('GET', 'me');
  });
  if (!me) return;
  Object.assign(session, me);
  const next = String(route.query.next ?? '');
  router.replace(next.startsWith('/admin/') ? next : '/admin');
}
</script>

<template>
  <form class="panel login" @submit.prevent="submit">
    <a class="brand" href="/" aria-label="На сайт"><BrandLogo /></a>
    <FormStatus :error="error" />
    <label class="field"><span>Логин</span><input v-model="form.login" name="login" autocomplete="username" required autofocus /></label>
    <label class="field"><span>Пароль</span><input v-model="form.password" name="password" type="password" autocomplete="current-password" required /></label>
    <button class="btn btn-primary" type="submit" :disabled="busy">Войти</button>
  </form>
</template>
