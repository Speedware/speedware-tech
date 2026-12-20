<script setup>
import { localize, t } from '../i18n.js';
import { productGroups, services } from '../catalog.js';
import { data } from '../data.js';
import { openFeedback } from '../feedback.js';
import BrandLogo from './BrandLogo.vue';

const year = new Date().getFullYear();
</script>

<template>
  <footer class="site-footer">
    <div class="footer-top">
      <div class="footer-brand">
        <RouterLink class="brand" :to="localize('/')" aria-label="Speedware"><BrandLogo /></RouterLink>
        <a class="footer-qr-card" href="https://t.me/antonio_kartonioo" target="_blank" rel="noopener">
          <img src="/image/clck.svg" :alt="t('footer.qr')" class="footer-qr-img" />
          <p class="footer-qr-caption">{{ t('footer.discuss') }}<br>{{ t('footer.in') }} <span class="accent">Telegram</span></p>
        </a>
      </div>
      <nav class="footer-nav" :aria-label="t('footer.map')">
        <div>
          <span class="footer-title">{{ t('nav.products') }}</span>
          <RouterLink v-for="group in productGroups" :key="group.id" :to="localize(`/products#${group.id}`)">{{ t(`groups.${group.id}`) }}</RouterLink>
        </div>
        <div v-if="data.site.categories.length">
          <span class="footer-title">{{ t('nav.software') }}</span>
          <RouterLink v-for="category in data.site.categories.slice(0, 6)" :key="category.id" :to="localize(`/software#${category.id}`)">{{ category.name }}</RouterLink>
        </div>
        <div>
          <span class="footer-title">Speedware</span>
          <RouterLink :to="localize('/blog')">{{ t('nav.blog') }}</RouterLink>
          <RouterLink v-for="service in services" :key="service.id" :to="localize(service.path)">{{ t(`services.${service.id}.name`) }}</RouterLink>
        </div>
        <div>
          <span class="footer-title">{{ t('footer.contacts') }}</span>
          <button type="button" @click="openFeedback()">{{ t('feedback.title') }}</button>
          <a href="https://github.com/speedware" target="_blank" rel="noopener">GitHub</a>
          <a href="https://set.ki/96XeJXm" target="_blank" rel="noopener">{{ t('footer.setka') }}</a>
          <a href="https://uptime.speedware.tech/status/speedware" target="_blank" rel="noopener">{{ t('footer.status') }}</a>
        </div>
      </nav>
    </div>
    <div class="footer-bottom">
      <span>© {{ year }} Speedware</span>
    </div>
  </footer>
</template>
