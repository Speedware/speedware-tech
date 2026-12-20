<script setup>
import { ref } from 'vue';
import { t } from '../../i18n.js';
import { products } from '../../catalog.js';
import { useInterval } from '../../timers.js';
import ProductLogo from '../ProductLogo.vue';

const connected = products.filter((product) => ['finman', 'nextgate', 'mobility', 'mate'].includes(product.id));
const signedIn = ref(false);
useInterval(() => { signedIn.value = !signedIn.value; }, 2800);
</script>

<template>
  <div class="project-preview">
    <div class="swid" :class="{ done: signedIn }">
      <div class="swid-head">
        <ProductLogo class="swid-app" :product="connected[0]" />
        <b>{{ t('preview.signIn') }}</b>
      </div>
      <div class="swid-button">
        <span><img src="/image/projects/swid.svg" alt="" />{{ t('preview.signInWith') }}</span>
        <span>✓ {{ t('preview.signedIn') }}</span>
      </div>
      <div class="swid-apps">
        <span>{{ t('preview.oneAccount') }}</span>
        <ProductLogo v-for="product in connected" :key="product.id" :product="product" />
      </div>
    </div>
  </div>
</template>
