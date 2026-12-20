<script setup>
import { computed, nextTick, onMounted, onUnmounted, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import { localize, t } from '../i18n.js';
import { data } from '../data.js';
import { categoryIcon, productGroups, productPath, services } from '../catalog.js';
import AppIcon from './AppIcon.vue';
import BrandLogo from './BrandLogo.vue';
import LanguageSwitch from './LanguageSwitch.vue';
import ProductBadge from './ProductBadge.vue';
import ProductLogo from './ProductLogo.vue';

const route = useRoute();
const header = ref(null);
const menuButton = ref(null);
const opened = ref(null);
const menuOpen = ref(false);
const langOpen = ref(false);
const megaHeight = ref(0);
const menuTop = ref(0);
const desktop = matchMedia('(min-width: 901px)');
let openTimer;
let closeTimer;

const menus = ['products', 'software', 'blog', 'services'];
const section = computed(() => ({ post: 'blog', anyscreen: 'products', fenestra: 'products' })[route.name] ?? route.name);
const columns = computed(() => {
  let order = 0;
  return productGroups.map((group) => ({ ...group, order: order++, items: group.items.map((product) => ({ ...product, order: order++ })) }));
});
const software = computed(() => data.site.categories.slice(0, 8).map((category) => ({
  ...category,
  items: data.site.software.filter((item) => item.category === category.id).slice(0, 4),
})));
const scrim = computed(() => menuOpen.value || (desktop.matches && opened.value !== null));

function fit() {
  const pane = header.value?.querySelector('.nav-item.open .nav-pane-inner');
  megaHeight.value = pane && desktop.matches ? pane.offsetHeight : 0;
}

function show(id) {
  clearTimeout(openTimer);
  clearTimeout(closeTimer);
  opened.value = id;
  if (id) langOpen.value = false;
  nextTick(fit);
}

function toggleMenu(open) {
  if (open) langOpen.value = false;
  if (open) menuTop.value = header.value.getBoundingClientRect().bottom;
  menuOpen.value = open;
  document.documentElement.style.overflow = open ? 'hidden' : '';
  if (!open) show(null);
}

function onClick(id, event) {
  const hovered = desktop.matches && event.detail > 0 && matchMedia('(hover: hover)').matches;
  show(id === opened.value && !hovered ? null : id);
}

function onLinkEnter(id, event) {
  if (event.pointerType !== 'mouse' || !desktop.matches) return;
  clearTimeout(closeTimer);
  clearTimeout(openTimer);
  openTimer = setTimeout(() => show(id), opened.value ? 60 : 110);
}

const keepOpen = () => clearTimeout(closeTimer);
const cancelOpen = () => clearTimeout(openTimer);

function onLeave(event) {
  if (event.pointerType !== 'mouse' || !desktop.matches) return;
  clearTimeout(openTimer);
  closeTimer = setTimeout(() => show(null), 220);
}

function onFocusOut(event) {
  if (desktop.matches && event.relatedTarget && !header.value.contains(event.relatedTarget)) show(null);
}

function onKeydown(event) {
  if (event.key !== 'Escape') return;
  const target = menuOpen.value ? menuButton.value : header.value.querySelector('.nav-item.open .nav-link');
  if (header.value.contains(document.activeElement)) target?.focus();
  toggleMenu(false);
}

const onViewportChange = () => toggleMenu(false);

watch(() => route.fullPath, () => toggleMenu(false));
watch(langOpen, (open) => { if (open) toggleMenu(false); });
onMounted(() => {
  document.addEventListener('keydown', onKeydown);
  desktop.addEventListener('change', onViewportChange);
  window.addEventListener('resize', fit);
});
onUnmounted(() => {
  document.documentElement.style.overflow = '';
  clearTimeout(openTimer);
  clearTimeout(closeTimer);
  document.removeEventListener('keydown', onKeydown);
  desktop.removeEventListener('change', onViewportChange);
  window.removeEventListener('resize', fit);
});
</script>

<template>
  <header ref="header" class="site-header" :class="{ 'menu-open': menuOpen }" :style="{ '--mega-h': `${megaHeight}px`, '--menu-top': `${menuTop}px` }" @pointerenter="keepOpen" @pointerleave="onLeave" @focusout="onFocusOut">
    <div class="mega-bg"></div>
    <nav class="navbar" :aria-label="t('nav.label')">
      <RouterLink class="brand" :to="localize('/')" aria-label="Speedware"><BrandLogo /></RouterLink>

      <ul id="navList" class="nav-list">
        <li v-for="id in menus" :key="id" class="nav-item" :class="{ open: opened === id }">
          <RouterLink v-if="id === 'blog'" class="nav-link" :class="{ current: section === id }" :to="localize('/blog')" @click="toggleMenu(false)" @pointerenter="onLinkEnter(null, $event)" @pointerleave="cancelOpen">{{ t('nav.blog') }}</RouterLink>
          <button v-else class="nav-link" :class="{ current: section === id }" type="button" :aria-expanded="opened === id" :aria-controls="`menu-${id}`" @click="onClick(id, $event)" @pointerenter="onLinkEnter(id, $event)" @pointerleave="cancelOpen">{{ t(`nav.${id}`) }}</button>
          <div v-if="id !== 'blog'" :id="`menu-${id}`" class="nav-pane" @click="$event.target.closest('a') && toggleMenu(false)">
            <div class="nav-pane-inner">
              <template v-if="id === 'products'">
                <div class="nav-columns">
                  <div v-for="group in columns" :key="group.id" class="nav-column">
                    <span class="nav-caption reveal" :style="{ '--i': group.order }">{{ t(`groups.${group.id}`) }}</span>
                    <RouterLink v-for="product in group.items" :key="product.id" class="nav-entry reveal" :to="localize(productPath(product))" :style="{ '--i': product.order }">
                      <ProductLogo class="nav-logo" :product="product" />
                      <span class="nav-entry-text">
                        <b>{{ t(`products.${product.id}.name`) }} <ProductBadge v-if="product.badge" :kind="product.badge" /></b>
                        <small>{{ t(`products.${product.id}.tagline`) }}</small>
                      </span>
                    </RouterLink>
                  </div>
                </div>
                <RouterLink class="nav-all reveal" :to="localize('/products')" :style="{ '--i': 12 }">{{ t('nav.allProducts') }} →</RouterLink>
              </template>

              <template v-else-if="id === 'software'">
                <div v-if="software.length" class="nav-columns nav-columns-4">
                  <div v-for="(category, i) in software" :key="category.id" class="nav-column">
                    <RouterLink class="nav-entry reveal" :to="localize(`/software#${category.id}`)" :style="{ '--i': i % 4 * 2 }">
                      <span class="nav-icon"><AppIcon :paths="categoryIcon(category.icon)" /></span>
                      <span class="nav-entry-text"><b>{{ category.name }}</b><small>{{ category.text }}</small></span>
                    </RouterLink>
                    <RouterLink v-for="item in category.items" :key="item.id" class="nav-sub reveal" :to="localize(`/software#app-${item.id}`)" :style="{ '--i': i % 4 * 2 + 1 }">{{ item.name }}</RouterLink>
                  </div>
                </div>
                <RouterLink class="nav-all reveal" :to="localize('/software')" :style="{ '--i': 8 }">{{ t('nav.allSoftware') }} →</RouterLink>
              </template>

              <template v-else>
                <div class="nav-columns">
                  <RouterLink v-for="(service, i) in services" :key="service.id" class="nav-entry reveal" :to="localize(service.path)" :style="{ '--i': i }">
                    <span class="nav-icon"><AppIcon :paths="service.icon" /></span>
                    <span class="nav-entry-text"><b>{{ t(`services.${service.id}.name`) }}</b><small>{{ t(`services.${service.id}.text`) }}</small></span>
                  </RouterLink>
                </div>
                <RouterLink class="nav-all reveal" :to="localize('/services')" :style="{ '--i': 2 }">{{ t('nav.allServices') }} →</RouterLink>
              </template>
            </div>
          </div>
        </li>
      </ul>

      <LanguageSwitch v-model:open="langOpen" />
      <button ref="menuButton" class="hamburger-btn" type="button" :aria-label="t('nav.menu')" :aria-expanded="menuOpen" aria-controls="navList" @click="toggleMenu(!menuOpen)">
        <span></span><span></span><span></span>
      </button>
    </nav>
  </header>
  <div class="nav-scrim" :class="{ visible: scrim }" @click="toggleMenu(false)"></div>
</template>
