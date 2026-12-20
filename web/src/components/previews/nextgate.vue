<script setup>
import { computed, ref } from 'vue';
import { t } from '../../i18n.js';
import { useInterval } from '../../timers.js';

const names = t('preview.countries');
const nodes = [['RU', 8], ['FI', 14], ['PL', 31], ['DE', 38], ['NL', 42], ['ES', 71], ['AE', 96], ['US', 128], ['JP', 164]];
const measure = () => nodes.map(([code, base]) => ({
  code,
  name: names[code],
  ping: Math.max(3, base + Math.round((Math.random() - 0.5) * base * 0.2)),
}));
const rows = ref(measure());
const best = computed(() => rows.value.reduce((a, b) => (b.ping < a.ping ? b : a)).code);
useInterval(() => { rows.value = measure(); }, 1800);
</script>

<template>
  <div class="project-preview">
    <div class="ng-panel">
      <div class="ng-head"><span>{{ t('preview.servers') }}</span></div>
      <ul class="ng-list">
        <li v-for="row in rows" :key="row.code" class="ng-row" :class="{ best: row.code === best }"><span class="ng-code">{{ row.code }}</span><span class="ng-name">{{ row.name }}</span><span class="ng-ping"><b>{{ row.ping }}</b> ms</span></li>
      </ul>
    </div>
  </div>
</template>
