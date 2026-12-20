<script setup>
import ChromePage from '../ChromePage.vue';
</script>

<template>
  <div class="project-preview">
    <div class="tandem" aria-hidden="true">
      <div class="tandem-monitor">
        <div class="tandem-screen tandem-desktop">
          <div class="win win-1c">
            <div class="win-bar"><b>1С:Предприятие</b></div>
            <div class="win-body"><span v-for="n in 5" :key="n" class="row"></span></div>
          </div>
          <div class="win win-word">
            <div class="win-bar"><b>Word</b></div>
            <div class="win-body"><div class="win-page"><span v-for="n in 4" :key="n"></span></div></div>
          </div>
          <div class="win win-chrome win-captured">
            <div class="win-bar"><b>Chrome</b></div>
            <div class="win-body"><ChromePage /></div>
          </div>
          <div class="taskbar"><span class="tb-start"></span><span class="tb-chrome"></span><span class="tb-word"></span><span class="tb-1c"></span></div>
        </div>
      </div>
      <div class="tandem-link"></div>
      <div class="tandem-monitor">
        <div class="tandem-screen tandem-mirror"><ChromePage /></div>
      </div>
    </div>
  </div>
</template>
