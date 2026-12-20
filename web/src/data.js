import { shallowReactive } from 'vue';

export const data = shallowReactive({ site: null, posts: [], post: null, failed: false });

const boot = JSON.parse(document.getElementById('boot')?.textContent ?? 'null');
const sites = new Map(boot ? [[boot.lang, Promise.resolve(boot.site)]] : []);
let bootPost = boot?.post ?? null;
let bootPosts = boot?.posts ?? null;

async function get(url) {
  const response = await fetch(url);
  if (response.status === 404) return null;
  if (!response.ok) throw new Error(`${url}: ${response.status}`);
  return response.json();
}

function site(lang) {
  if (!sites.has(lang)) {
    const request = get(`/api/site?lang=${lang}`);
    request.catch(() => sites.delete(lang));
    sites.set(lang, request);
  }
  return sites.get(lang);
}

async function post(slug, lang) {
  const ready = bootPost;
  bootPost = null;
  if (ready?.slug === slug && boot.lang === lang) return ready;
  return get(`/api/posts/${encodeURIComponent(slug)}?lang=${lang}`);
}

function posts(lang) {
  const ready = bootPosts;
  bootPosts = null;
  return ready ?? get(`/api/posts?lang=${lang}`);
}

export function resetSite() {
  sites.clear();
}

export async function loadData(route, lang) {
  try {
    const [siteData, postList, postData] = await Promise.all([
      site(lang),
      route.name === 'blog' ? posts(lang) : [],
      route.name === 'post' ? post(route.params.slug, lang) : null,
    ]);
    return { site: siteData, posts: postList, post: postData, failed: false };
  } catch {
    return { failed: true };
  }
}
