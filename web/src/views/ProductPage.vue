<script setup>
import { computed, onMounted, ref } from 'vue';
import { formatSize, localize, t } from '../i18n.js';
import { products } from '../catalog.js';
import { addCopyButton } from '../copy.js';
import { data } from '../data.js';
import { openFeedback } from '../feedback.js';
import AnyscreenPanel from '../components/AnyscreenPanel.vue';
import FenestraSetup from '../components/FenestraSetup.vue';
import ProductLogo from '../components/ProductLogo.vue';
import AnyscreenPreview from '../components/previews/anyscreen.vue';
import FenestraPreview from '../components/previews/fenestra.vue';

const props = defineProps({ id: { type: String, required: true } });
const product = products.find((item) => item.id === props.id);
const name = t(`products.${props.id}.name`);
const page = t(`productPages.${props.id}`);
const preview = { anyscreen: AnyscreenPreview, fenestra: FenestraPreview }[props.id];
const command = ref(null);
const image = computed(() => data.site.software.find((item) => item.category === props.id && item.fileSize));

onMounted(() => addCopyButton(command.value));
</script>

<template>
  <main>
    <header class="product-hero">
      <div class="product-intro">
        <RouterLink class="article-back" :to="localize('/products')">← {{ t('nav.products') }}</RouterLink>
        <div class="product-name"><ProductLogo class="project-logo" :product="product" />{{ name }}</div>
        <h1>{{ page.title }}</h1>
        <p>{{ page.lead }}</p>
        <div class="hero-actions">
          <a v-if="image" class="btn btn-primary" :href="`/software/${image.id}/download`" download>{{ t('productPages.download') }} · {{ formatSize(image.fileSize) }}</a>
          <button class="btn" :class="{ 'btn-primary': !image }" type="button" @click="openFeedback(id)">{{ t('productPages.discuss') }}</button>
          <a v-if="product.player" class="btn" :href="product.player">{{ t('productPages.player') }}</a>
          <a class="btn" :href="product.url" target="_blank" rel="noopener">GitHub</a>
        </div>
      </div>
      <component :is="preview" class="product-visual" aria-hidden="true" />
    </header>

    <section class="section section-alt section-group">
      <div class="section-head"><h2>{{ t('productPages.features') }}</h2></div>
      <div class="features">
        <div v-for="item in page.features" :key="item.title" class="feature"><h3>{{ item.title }}</h3><p>{{ item.text }}</p></div>
      </div>
    </section>

    <section v-if="id === 'anyscreen'" class="section section-group">
      <div class="section-head"><h2>{{ t('productPages.panel') }}</h2></div>
      <AnyscreenPanel />
    </section>
    <section v-else class="section section-group"><FenestraSetup /></section>

    <section class="section section-alt section-group">
      <div class="section-head"><h2>{{ t('productPages.start') }}</h2></div>
      <ol class="steps">
        <li v-for="(item, i) in page.steps" :key="item.title"><span class="step-number">{{ i + 1 }}</span><h3>{{ item.title }}</h3><p>{{ item.text }}</p></li>
      </ol>
      <h3 v-if="id === 'fenestra'" class="product-build">{{ t('productPages.build') }}</h3>
      <div class="prose product-command"><pre ref="command"><code>{{ product.install }}</code></pre></div>
    </section>
  </main>
</template>
