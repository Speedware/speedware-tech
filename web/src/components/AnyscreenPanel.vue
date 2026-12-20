<script setup>
import { t } from '../i18n.js';

const shots = [['devices', 1188 / 2000], ['playlist', 580 / 1400], ['schedules', 580 / 1400]];
const captions = t('productPages.anyscreen.shots');
</script>

<template>
  <div class="shots">
    <figure v-for="([name, ratio], i) in shots" :key="name" class="shot">
      <img :src="`/image/projects/anyscreen/${name}.webp`" :alt="captions[i]" width="1400" :height="Math.round(1400 * ratio)" loading="lazy" />
      <figcaption>{{ captions[i] }}</figcaption>
    </figure>
  </div>
</template>
