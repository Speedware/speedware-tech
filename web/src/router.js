import { createRouter, createWebHistory } from 'vue-router';
import { languages, loadLocale, setLocale, t } from './i18n.js';
import { data, loadData } from './data.js';
import Home from './views/Home.vue';
import Products from './views/Products.vue';
import ProductPage from './views/ProductPage.vue';
import Software from './views/Software.vue';
import Blog from './views/Blog.vue';
import Post from './views/Post.vue';
import Services from './views/Services.vue';
import NotFound from './views/NotFound.vue';

const prefix = `/:lang(${languages.slice(1).map((item) => item.id).join('|')})?`;

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/admin', component: () => import('./admin/Admin.vue'), meta: { admin: true }, children: [
      { path: '', component: () => import('./admin/Overview.vue'), meta: { title: 'Обзор', section: 'overview' } },
      { path: 'login', component: () => import('./admin/Login.vue'), meta: { title: 'Вход', guest: true } },
      { path: 'posts', component: () => import('./admin/Posts.vue'), meta: { title: 'Статьи', section: 'posts' } },
      { path: 'posts/:id(new|\\d+)', component: () => import('./admin/PostForm.vue'), meta: { title: 'Статья', section: 'posts' } },
      { path: 'software', component: () => import('./admin/Software.vue'), meta: { title: 'Софт', section: 'software' } },
      { path: 'software/:id(new|\\d+)', component: () => import('./admin/SoftwareForm.vue'), meta: { title: 'Программа', section: 'software' } },
      { path: 'software/categories', component: () => import('./admin/Categories.vue'), meta: { title: 'Категории', section: 'software' } },
      { path: 'messages', component: () => import('./admin/Messages.vue'), meta: { title: 'Заявки', section: 'messages' } },
      { path: 'banner', component: () => import('./admin/Banner.vue'), meta: { title: 'Баннер', section: 'banner' } },
      { path: 'settings', component: () => import('./admin/Settings.vue'), meta: { title: 'Настройки', section: 'settings' } },
      { path: ':rest(.*)*', redirect: '/admin' },
    ] },
    { path: prefix, name: 'home', component: Home },
    { path: `${prefix}/products`, name: 'products', component: Products },
    { path: `${prefix}/products/anyscreen`, name: 'anyscreen', component: ProductPage, props: { id: 'anyscreen' } },
    { path: `${prefix}/products/fenestra`, name: 'fenestra', component: ProductPage, props: { id: 'fenestra' } },
    { path: `${prefix}/software`, name: 'software', component: Software },
    { path: `${prefix}/blog`, name: 'blog', component: Blog },
    { path: `${prefix}/blog/:slug`, name: 'post', component: Post },
    { path: `${prefix}/services`, name: 'services', component: Services },
    { path: `${prefix}/about`, redirect: (to) => ({ name: 'home', params: to.params, hash: '#about' }) },
    { path: `${prefix}/:rest(.*)*`, name: 'notFound', component: NotFound },
  ],
  scrollBehavior(to, from, saved) {
    if (saved) return saved;
    if (to.hash) {
      const header = document.querySelector('.site-header')?.offsetHeight ?? 0;
      return { el: to.hash, top: header + 24, behavior: to.path === from.path ? 'smooth' : 'instant' };
    }
    if (from.name && to.name === from.name && to.params.slug === from.params.slug && to.params.lang !== from.params.lang) return false;
    return { top: 0, behavior: 'instant' };
  },
});

router.beforeEach(async (to, from) => {
  if (from.name && to.path === from.path && !data.failed) return;
  const lang = to.meta.admin ? 'ru' : to.params.lang || 'ru';
  const [locale, loaded] = await Promise.all([loadLocale(lang), to.meta.admin ? {} : loadData(to, lang)]);
  to.meta.commit = () => {
    setLocale(locale);
    Object.assign(data, loaded);
  };
});

function pageTitle(to) {
  if (to.meta.admin) return `${to.meta.title} · Speedware Admin`;
  if (to.name === 'home') return t('meta.home.title');
  const title = to.name === 'post' && data.post ? data.post.title : t(`meta.${to.name === 'post' ? 'notFound' : to.name}.title`);
  return `${title} · Speedware`;
}

router.afterEach((to, from, failure) => {
  if (failure) return;
  to.meta.commit?.();
  document.title = pageTitle(to);
});

export default router;
