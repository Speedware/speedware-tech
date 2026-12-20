<script setup>
import { onMounted, onUnmounted, ref } from 'vue';
import { localize, t } from '../i18n.js';
import { featured, productPath, products } from '../catalog.js';
import { useInterval } from '../timers.js';
import AppIcon from '../components/AppIcon.vue';
import BrandLogo from '../components/BrandLogo.vue';
import HomeSlides from '../components/HomeSlides.vue';
import ProductCard from '../components/ProductCard.vue';

const words = t('home.heroWords');
const word = ref(0);
useInterval(() => { word.value = (word.value + 1) % words.length; }, 4000);

const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
const shuffled = products.map((product) => [Math.random(), product]).sort((a, b) => a[0] - b[0]).map(([, product]) => product);
const tiles = ref(shuffled.slice(0, 8).map((product) => ({ faces: [product, product], turns: 0 })));
const reserve = shuffled.slice(8);
const hovered = ref(-1);
let last = -1;
let flipTimer;

const shown = (tile) => tile.faces[tile.turns % 2];

function flipRandomTile() {
  const free = tiles.value.map((_, i) => i).filter((i) => i !== hovered.value && i !== last);
  last = free[Math.floor(Math.random() * free.length)];
  const tile = tiles.value[last];
  reserve.push(shown(tile));
  tile.faces[(tile.turns + 1) % 2] = reserve.shift();
  tile.turns += 1;
}

function scheduleFlip() {
  flipTimer = setTimeout(() => {
    if (!document.hidden) flipRandomTile();
    scheduleFlip();
  }, 4000 + Math.random() * 3000);
}

onMounted(() => { if (!still) scheduleFlip(); });
onUnmounted(() => clearTimeout(flipTimer));

const aboutIcons = [
  '<path d="M2 12s3.5-7 10-7 10 7 10 7-3.5 7-10 7-10-7-10-7z"/><circle cx="12" cy="12" r="3"/>',
  '<rect x="4" y="4" width="16" height="16" rx="2"/><rect x="9" y="9" width="6" height="6"/><path d="M9 2v2M15 2v2M9 20v2M15 20v2M2 9h2M2 15h2M20 9h2M20 15h2"/>',
  '<circle cx="12" cy="12" r="9"/><circle cx="12" cy="12" r="5"/><circle cx="12" cy="12" r="1"/>',
];
</script>

<template>
  <main>
    <div class="first-screen">
      <HomeSlides>
        <div class="hero">
          <div class="hero-content">
            <h1>
              <span class="hero-line">{{ t('home.heroStart') }} <Transition name="word" mode="out-in"><span :key="word" class="changing-word">{{ words[word] }}</span></Transition></span>
              <span class="hero-line">{{ t('home.heroEnd') }}</span>
            </h1>
            <p>{{ t('home.lead') }}</p>
            <div class="hero-actions">
              <RouterLink class="btn btn-primary" :to="localize('/products')">{{ t('nav.products') }}</RouterLink>
              <RouterLink class="btn" :to="localize('/services')">{{ t('nav.services') }}</RouterLink>
            </div>
          </div>

          <div class="hub">
            <template v-for="(tile, i) in tiles" :key="i">
              <span v-if="i === 4" class="hub-cell hub-core"><BrandLogo mark-only /></span>
              <RouterLink class="hub-cell" :to="localize(productPath(shown(tile)))" :aria-label="t(`products.${shown(tile).id}.name`)" @pointerenter="hovered = i" @pointerleave="hovered = -1" @focus="hovered = i" @blur="hovered = -1">
                <span class="tile-card" :style="{ transform: `rotateX(${tile.turns * 180}deg)` }">
                  <span v-for="(product, side) in tile.faces" :key="side" class="tile-face" :class="product.tile && `tile-${product.tile}`"><img :src="`/image/projects/${product.id}.svg`" :style="{ scale: product.scale }" alt="" /><span>{{ t(`products.${product.id}.name`) }}</span></span>
                </span>
              </RouterLink>
            </template>
          </div>
        </div>
      </HomeSlides>

      <div class="marquee-container">
        <div class="marquee-track">
          <div v-for="copy in 2" :key="copy" class="marquee-content" :aria-hidden="copy === 2">
            <span v-for="phrase in t('phrases')" :key="phrase">{{ phrase }}</span>
          </div>
        </div>
      </div>
    </div>

    <section id="about" class="section">
      <div class="section-head">
        <h2>{{ t('aboutPage.title') }}</h2>
        <p><strong>Speedware</strong> {{ t('aboutPage.lead') }}</p>
      </div>
      <div class="cards">
        <div v-for="(card, i) in t('aboutPage.cards')" :key="i" class="card">
          <span class="card-index">0{{ i + 1 }}</span>
          <AppIcon class="card-icon" :paths="aboutIcons[i]" />
          <h3>{{ card.title }}</h3>
          <p>{{ card.text }}</p>
        </div>
      </div>
    </section>

    <section class="section section-alt">
      <div class="section-head">
        <h2>{{ t('home.featured') }}</h2>
      </div>
      <div class="projects-grid"><ProductCard v-for="product in featured" :key="product.id" :product="product" /></div>
    </section>
  </main>
</template>
