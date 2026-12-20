<script setup>
import { onMounted, onUnmounted, ref, watch } from 'vue';
import { localize, t } from '../i18n.js';
import { products } from '../catalog.js';
import KioskBoot from './KioskBoot.vue';
import PhotoCredit from './PhotoCredit.vue';
import ProductLogo from './ProductLogo.vue';

const product = (id) => products.find((item) => item.id === id);
const banners = [
  { id: 'anyscreen', product: product('anyscreen'), title: t('productPages.anyscreen.title'), text: t('productPages.anyscreen.lead'), path: '/products/anyscreen', action: t('productPages.more', { name: 'Anyscreen' }) },
  { id: 'fenestra', product: product('fenestra'), title: t('productPages.fenestra.title'), text: t('productPages.fenestra.lead'), path: '/products/fenestra', action: t('productPages.more', { name: 'Fenestra' }) },
  { id: 'calsync', product: product('calsync'), title: t('home.calsync.title'), text: t('home.calsync.text'), url: 'https://uni-port.ru', action: t('products.open', { name: 'uni-port.ru' }) },
  { id: 'printing', title: t('services.printing.name'), text: t('servicesPage.printText') },
];
const titles = [t('home.lead'), ...banners.map((banner) => banner.title)];
const active = ref(0);
const reached = ref(0);
const paused = ref(false);
const hidden = ref(document.hidden);

watch(active, (index) => { reached.value = Math.max(reached.value, index); });
const next = () => { active.value = (active.value + 1) % titles.length; };
const onVisibility = () => { hidden.value = document.hidden; };

onMounted(() => document.addEventListener('visibilitychange', onVisibility));
onUnmounted(() => document.removeEventListener('visibilitychange', onVisibility));
</script>

<template>
  <section class="slides" :class="[`slides-${active ? banners[active - 1].id : 'home'}`, { paused: paused || hidden }]">
    <div class="slide" :class="{ active: active === 0 }" :inert="active !== 0"><slot /></div>
    <div v-for="(banner, i) in banners" :key="banner.id" class="slide promo" :class="[`promo-${banner.id}`, { active: active === i + 1 }]" :inert="active !== i + 1">
      <div class="promo-text">
        <div v-if="banner.product" class="product-name"><ProductLogo class="project-logo" :product="banner.product" />{{ t(`products.${banner.id}.name`) }}</div>
        <h2>{{ banner.title }}</h2>
        <p>{{ banner.text }}</p>
        <a v-if="banner.url" class="btn" :href="banner.url" target="_blank" rel="noopener">{{ banner.action }} ↗</a>
        <RouterLink v-else-if="banner.path" class="btn" :to="localize(banner.path)">{{ banner.action }}</RouterLink>
      </div>
      <div v-if="i <= reached" class="promo-visual">
        <img v-if="banner.id === 'anyscreen'" src="/image/projects/anyscreen/devices.webp" alt="" width="2000" height="1188" />
        <KioskBoot v-else-if="banner.id === 'fenestra'" />
        <img v-else-if="banner.id === 'calsync'" src="/image/projects/previews/calsync-university.webp" alt="" width="1536" height="1024" />
        <template v-else><img src="/image/printing/a1.webp" alt="" width="1600" height="1068" /><PhotoCredit /></template>
      </div>
    </div>
    <div class="slides-nav" role="group" :aria-label="t('home.slides')">
      <button v-for="(title, i) in titles" :key="i" class="slides-dot" type="button" :aria-label="title" :aria-current="active === i" @click="active = i"><span v-if="active === i" class="slides-progress" @animationend="next"></span></button>
      <button class="slides-pause" :class="{ stopped: paused }" type="button" :aria-label="t(paused ? 'home.resume' : 'home.pause')" @click="paused = !paused"></button>
    </div>
  </section>
</template>
