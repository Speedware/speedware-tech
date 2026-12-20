<script setup>
import { computed, ref } from 'vue';
import { t } from '../../i18n.js';
import { pad, useInterval } from '../../timers.js';

const files = [['11-15-00', 412], ['11-00-00', 398], ['10-45-00', 421]];
const seconds = ref(12 * 60 + 34);
const elapsed = computed(() => `00:${pad(Math.floor(seconds.value / 60))}:${pad(seconds.value % 60)}`);
useInterval(() => { seconds.value = (seconds.value + 1) % (15 * 60); }, 1000);
</script>

<template>
  <div class="project-preview">
    <div class="scr-panel">
      <div class="scr-head">
        <span>Scrlog</span>
        <span class="scr-rec"><i></i>REC <b>{{ elapsed }}</b></span>
      </div>
      <dl class="scr-meta">
        <div><dt>{{ t('preview.schedule') }}</dt><dd>{{ t('preview.scheduleValue') }}</dd></div>
        <div><dt>{{ t('preview.keep') }}</dt><dd>{{ t('preview.keepValue') }}</dd></div>
      </dl>
      <ul class="scr-files">
        <li class="scr-file scr-file-live"><span>rec_17-12-2026_11-30-00.mkv</span><span>{{ t('preview.live') }}</span></li>
        <li v-for="[time, size] in files" :key="time" class="scr-file"><span>rec_17-12-2026_{{ time }}.mkv</span><span>{{ size }} {{ t('units')[2] }}</span></li>
      </ul>
      <div class="scr-sync">{{ t('preview.copying') }} <code>\\nas\records</code> <span>✓</span></div>
    </div>
  </div>
</template>
