<script setup>
import { localize, t } from '../i18n.js';
</script>

<template>
  <main class="hero notfound">
    <div class="hero-content">
      <div class="nf-code" aria-hidden="true">4<span class="accent">0</span>4</div>
      <h1>{{ t('notFound.title') }}</h1>
      <p>{{ t('notFound.text') }}</p>
      <div class="hero-actions">
        <RouterLink class="btn btn-primary" :to="localize('/')">{{ t('notFound.home') }}</RouterLink>
        <RouterLink class="btn" :to="localize('/products')">{{ t('nav.products') }}</RouterLink>
      </div>
    </div>
  </main>
</template>
