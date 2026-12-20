<script setup>
import { t } from '../i18n.js';
import { openFeedback } from '../feedback.js';
import PhotoCredit from '../components/PhotoCredit.vue';
</script>

<template>
  <main>
    <div class="page-head">
      <span class="eyebrow">{{ t('nav.services') }}</span>
      <h1>{{ t('servicesPage.title') }}</h1>
      <p>{{ t('servicesPage.lead') }}</p>
    </div>

    <section id="development" class="section section-alt section-group">
      <div class="service">
        <div class="service-text">
          <h2>{{ t('services.development.name') }}</h2>
          <p>{{ t('servicesPage.devText') }}</p>
          <ul class="service-list"><li v-for="item in t('servicesPage.devList')" :key="item">{{ item }}</li></ul>
          <button class="btn btn-primary" type="button" @click="openFeedback('development')">{{ t('servicesPage.devButton') }}</button>
        </div>
        <div class="service-visual">
          <div class="code-window" aria-hidden="true">
            <div class="code-bar"><i></i><i></i><i></i></div>
            <div class="code-lines">
              <span><em>const</em> project = <b>speedware</b>.create({</span>
              <span>&nbsp;&nbsp;idea: <q>'{{ t('servicesPage.codeIdea') }}'</q>,</span>
              <span>&nbsp;&nbsp;platforms: [<q>'web'</q>, <q>'ios'</q>, <q>'windows'</q>],</span>
              <span>});</span>
              <span>&nbsp;</span>
              <span><em>await</em> project.build();</span>
              <span><em>await</em> project.launch();</span>
              <span class="code-ok">{{ t('servicesPage.codeDone') }}</span>
            </div>
          </div>
        </div>
      </div>
    </section>

    <section id="printing" class="section section-group">
      <div class="service service-reverse">
        <div class="service-text">
          <h2>{{ t('services.printing.name') }}</h2>
          <p>{{ t('servicesPage.printText') }}</p>
          <ul class="service-list"><li v-for="item in t('servicesPage.printList')" :key="item">{{ item }}</li></ul>
          <button class="btn btn-primary" type="button" @click="openFeedback('printing')">{{ t('servicesPage.printButton') }}</button>
        </div>
        <div class="service-photos">
          <img src="/image/printing/a1.webp" alt="Bambu Lab A1" width="1600" height="1068" />
          <img src="/image/printing/a1-screen.webp" alt="Bambu Lab A1" width="800" height="534" loading="lazy" />
          <img src="/image/printing/a1-part.webp" alt="Bambu Lab A1" width="800" height="534" loading="lazy" />
          <PhotoCredit />
        </div>
      </div>
    </section>
  </main>
</template>
