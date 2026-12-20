<script setup>
import { reactive } from 'vue';
import { languages } from '../i18n.js';
import { api, session } from './api.js';
import { translationState, useStatus, useTranslation } from './form.js';
import FormStatus from './FormStatus.vue';

const { error, notice, busy, run } = useStatus();
const form = reactive({ current: '', password: '', repeat: '' });
const translation = useTranslation();
const targets = languages.slice(1).map((item) => item.name).join(', ');

async function submit() {
  const done = await run(async () => {
    if (form.password !== form.repeat) throw new Error('Новые пароли не совпадают');
    return api('PUT', 'password', { current: form.current, password: form.password });
  }, 'Пароль изменён. На других устройствах нужно войти заново.');
  if (done) Object.assign(form, { current: '', password: '', repeat: '' });
}
</script>

<template>
  <div class="admin-title"><h1>Настройки</h1></div>
  <div class="settings">
    <section class="panel">
      <div class="panel-title"><h2>Перевод</h2><span v-if="translation" class="badge" :class="translation.enabled && !translation.error ? 'badge-soon' : 'badge-restart'">{{ translationState(translation).value }}</span></div>
      <p>Статьи, описания программ и баннер переводятся с русского бесплатным переводчиком LibreTranslate, он работает на этом же сервере. Языки: {{ targets }}.</p>
      <template v-if="translation?.enabled">
        <div class="progress" role="progressbar" :aria-valuenow="translation.ready" aria-valuemin="0" :aria-valuemax="translation.total"><i :style="{ transform: `scaleX(${translation.total ? translation.ready / translation.total : 1})` }"></i><span>Переведено {{ translation.ready }} из {{ translation.total }} фрагментов</span></div>
        <FormStatus :error="translation.error" />
        <p class="muted">После правки переводятся только изменённые абзацы. Код в статьях не переводится. При ошибке сайт повторит попытку через минуту.</p>
      </template>
      <p v-else-if="translation" class="muted">Переводчик не подключён: адрес задаётся в переменной TRANSLATE_URL. Пока его нет, на всех языках показывается русский текст.</p>
    </section>
    <form class="panel" @submit.prevent="submit">
      <div class="panel-title"><h2>Пароль</h2></div>
      <FormStatus :error="error" :notice="notice" />
      <input type="text" name="username" :value="session.login" autocomplete="username" hidden />
      <label class="field"><span>Текущий пароль</span><input v-model="form.current" name="current" type="password" autocomplete="current-password" required /></label>
      <label class="field"><span>Новый пароль <small>не короче 10 символов</small></span><input v-model="form.password" name="password" type="password" autocomplete="new-password" minlength="10" maxlength="200" required /></label>
      <label class="field"><span>Новый пароль ещё раз</span><input v-model="form.repeat" name="repeat" type="password" autocomplete="new-password" minlength="10" maxlength="200" required /></label>
      <button class="btn btn-primary" type="submit" :disabled="busy">Изменить пароль</button>
    </form>
  </div>
</template>
