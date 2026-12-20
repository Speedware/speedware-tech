<script setup>
import { useRoute } from 'vue-router';
import { data } from './data.js';
import { t } from './i18n.js';
import FeedbackForm from './components/FeedbackForm.vue';
import SiteBanner from './components/SiteBanner.vue';
import SiteHeader from './components/SiteHeader.vue';
import SiteFooter from './components/SiteFooter.vue';

const route = useRoute();
const reload = () => location.reload();
</script>

<template>
  <RouterView v-if="route.meta.admin" />
  <main v-else-if="data.failed" class="load-error">
    <p>{{ t('error.text') }}</p>
    <button class="btn" type="button" @click="reload">{{ t('error.retry') }}</button>
  </main>
  <div v-else-if="data.site" class="site" :class="{ 'has-banner': data.site.banner }">
    <SiteBanner v-if="data.site.banner" :banner="data.site.banner" />
    <SiteHeader />
    <RouterView :key="route.path" />
    <SiteFooter />
    <FeedbackForm />
  </div>
</template>
