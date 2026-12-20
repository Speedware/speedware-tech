<script setup>
import { reactive, ref } from 'vue';
import { resetSite } from '../data.js';
import { readableOn } from '../color.js';
import { api } from './api.js';
import { useStatus, useUnsaved } from './form.js';
import FormHead from './FormHead.vue';
import TranslateNote from './TranslateNote.vue';

const colors = [['#6a43db', 'Фиолетовый'], ['#0d0c2f', 'Тёмно-синий'], ['#2563eb', 'Синий'], ['#15803d', 'Зелёный'], ['#facc15', 'Жёлтый'], ['#f97316', 'Оранжевый'], ['#dc2626', 'Красный']];
const banner = reactive({ enabled: false, color: '#6a43db', linkUrl: '', text: '', linkText: '' });
const ready = ref(false);
const { error, notice, busy, run } = useStatus();
const { dirty, reset } = useUnsaved(banner);

async function fill(value) {
  Object.assign(banner, value);
  ready.value = true;
  await reset();
}

run(async () => fill(await api('GET', 'banner')));

async function save() {
  const saved = await run(() => api('PUT', 'banner', banner), 'Сохранено');
  if (!saved) return;
  resetSite();
  await fill(saved);
}
</script>

<template>
  <form @submit.prevent="save">
    <FormHead title="Баннер" :ready="ready" :dirty="dirty" :busy="busy" :notice="notice" :error="error">
      <label class="switch"><input v-model="banner.enabled" type="checkbox" name="enabled" /><i></i>Показывать на сайте</label>
    </FormHead>
    <template v-if="ready">
      <div class="browser" :class="{ off: !banner.enabled }">
        <div class="browser-bar"><i></i><i></i><i></i><span>speedware.tech</span></div>
        <div class="banner" :style="{ background: banner.color, color: readableOn(banner.color) }"><span>{{ banner.text || 'Текст баннера' }}</span><a v-if="banner.linkText && banner.linkUrl">{{ banner.linkText }} →</a></div>
        <div class="browser-page"><i></i><i></i><i></i></div>
      </div>
      <div class="panel">
        <label class="field"><span>Текст</span><input v-model="banner.text" name="text" maxlength="200" /></label>
        <div class="field-row">
          <label class="field"><span>Подпись ссылки <small>необязательно</small></span><input v-model="banner.linkText" name="linkText" maxlength="60" /></label>
          <label class="field"><span>Адрес ссылки</span><input v-model="banner.linkUrl" name="linkUrl" maxlength="500" placeholder="/blog или https://" /></label>
        </div>
        <div class="field">
          <span>Цвет</span>
          <div class="colors">
            <button v-for="[color, name] in colors" :key="color" type="button" class="swatch" :class="{ active: banner.color === color }" :style="{ background: color }" :aria-label="name" :title="name" @click="banner.color = color"></button>
            <label class="color-custom"><input v-model="banner.color" type="color" name="color" /> Свой цвет</label>
          </div>
        </div>
        <TranslateNote />
      </div>
    </template>
  </form>
</template>
