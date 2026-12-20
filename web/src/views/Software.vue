<script setup>
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import { formatSize, localize, t } from '../i18n.js';
import { data } from '../data.js';
import { categoryIcon, ownApps, productPath } from '../catalog.js';
import AppIcon from '../components/AppIcon.vue';
import ProductCard from '../components/ProductCard.vue';

const route = useRoute();
const groups = computed(() => data.site.categories.map((category) => ({
  ...category,
  items: data.site.software.filter((item) => item.category === category.id),
})));
const image = (product) => data.site.software.find((item) => item.category === product.id && item.fileSize);
</script>

<template>
  <main>
    <div class="page-head">
      <span class="eyebrow">{{ t('nav.software') }}</span>
      <h1>{{ t('softwarePage.title') }}</h1>
      <p>{{ t('softwarePage.lead') }}</p>
      <nav v-if="groups.length" class="chips" :aria-label="t('softwarePage.categories')">
        <RouterLink v-for="group in groups" :key="group.id" class="chip" :to="{ hash: `#${group.id}` }"><AppIcon :paths="categoryIcon(group.icon)" />{{ group.name }}</RouterLink>
      </nav>
    </div>
    <section class="section section-alt section-group">
      <div class="section-head"><h2>{{ t('softwarePage.own') }}</h2></div>
      <div class="projects-grid">
        <ProductCard v-for="product in ownApps" :key="product.id" :product="product">
          <span class="app-platform">{{ product.platform }}</span>
          <div class="app-actions">
            <a v-if="image(product)" class="btn btn-primary btn-small" :href="`/software/${image(product).id}/download`" download>{{ t('productPages.download') }} · {{ formatSize(image(product).fileSize) }}</a>
            <a v-if="product.download" class="btn btn-primary btn-small" :href="product.download">{{ t('softwarePage.download') }}</a>
            <RouterLink v-if="product.install" class="btn btn-small" :class="{ 'btn-primary': !image(product) }" :to="localize(productPath(product))">{{ t('productPages.more', { name: t(`products.${product.id}.name`) }) }}</RouterLink>
            <a v-if="product.player" class="btn btn-small" :href="product.player">{{ t('productPages.player') }}</a>
          </div>
        </ProductCard>
      </div>
    </section>
    <section v-for="(group, i) in groups" :id="group.id" :key="group.id" class="section section-group" :class="{ 'section-alt': i % 2 === 1 }">
      <div class="section-head"><h2>{{ group.name }}</h2><p v-if="group.text">{{ group.text }}</p></div>
      <div v-if="group.items.length" class="apps-grid">
        <article v-for="item in group.items" :id="`app-${item.id}`" :key="item.id" class="app" :class="{ target: route.hash === `#app-${item.id}` }">
          <div class="app-head"><h3>{{ item.name }}</h3><span v-if="item.version" class="app-version">{{ item.version }}</span></div>
          <p v-if="item.description">{{ item.description }}</p>
          <span v-if="item.platform" class="app-platform">{{ item.platform }}</span>
          <div class="app-actions">
            <a v-if="item.fileSize" class="btn btn-primary btn-small" :href="`/software/${item.id}/download`" download>{{ t('softwarePage.download') }} · {{ formatSize(item.fileSize) }}</a>
            <a v-if="item.url" class="btn btn-small" :href="item.url" target="_blank" rel="noopener">{{ t('softwarePage.site') }} ↗</a>
          </div>
        </article>
      </div>
      <p v-else class="empty">{{ t('softwarePage.empty') }}</p>
    </section>
  </main>
</template>
