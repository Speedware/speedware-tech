<script setup>
import { t } from '../i18n.js';
import { productGroups } from '../catalog.js';
import ProductCard from '../components/ProductCard.vue';
</script>

<template>
  <main>
    <div class="page-head">
      <span class="eyebrow">{{ t('nav.products') }}</span>
      <h1>{{ t('productsPage.title') }}</h1>
      <p>{{ t('productsPage.lead') }}</p>
    </div>
    <section v-for="(group, i) in productGroups" :id="group.id" :key="group.id" class="section section-group" :class="{ 'section-alt': i % 2 === 0 }">
      <div class="section-head"><h2>{{ t(`groups.${group.id}`) }}</h2></div>
      <div class="projects-grid"><ProductCard v-for="product in group.items" :key="product.id" :product="product" /></div>
    </section>
  </main>
</template>
