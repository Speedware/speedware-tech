import { createApp } from 'vue';
import App from './App.vue';
import router from './router.js';
import './fonts.css';
import './style.css';

const app = createApp(App).use(router);
router.isReady().finally(() => app.mount('#app'));
