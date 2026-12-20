<script setup>
import { localize, t } from '../i18n.js';
import { productPath } from '../catalog.js';
import ProductBadge from './ProductBadge.vue';
import ProductLogo from './ProductLogo.vue';

const props = defineProps({ product: { type: Object, required: true } });
const previews = import.meta.glob('./previews/*.vue', { eager: true, import: 'default' });
const preview = previews[`./previews/${props.product.id}.vue`];
const name = t(`products.${props.product.id}.name`);
</script>

<template>
  <article :id="product.id" class="project">
    <component :is="preview" />
    <div class="project-body">
      <div class="project-head">
        <ProductLogo class="project-logo" :product="product" />
        <div class="project-title">
          <h3>{{ name }}</h3>
          <ProductBadge v-if="product.badge" :kind="product.badge" />
        </div>
        <RouterLink v-if="product.install" class="project-link" :to="localize(productPath(product))" :aria-label="t('productPages.more', { name })">→</RouterLink>
        <a v-else-if="product.url" class="project-link" :href="product.url" target="_blank" rel="noopener" :aria-label="t('products.open', { name })">↗</a>
      </div>
      <p>{{ t(`products.${product.id}.text`) }}</p>
      <slot />
    </div>
  </article>
</template>
