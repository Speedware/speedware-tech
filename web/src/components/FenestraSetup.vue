<script setup>
import { t } from '../i18n.js';
import KioskBoot from './KioskBoot.vue';
</script>

<template>
  <div class="service">
    <div class="service-text">
      <h2>{{ t('productPages.fenestra.setup.title') }}</h2>
      <p>{{ t('productPages.fenestra.setup.text') }}</p>
      <ul class="service-list"><li v-for="item in t('productPages.fenestra.setup.list')" :key="item">{{ item }}</li></ul>
    </div>
    <KioskBoot />
  </div>
</template>
