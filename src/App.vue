<script setup lang="ts">
import NavBar from '@/components/NavBar.vue'
import FooterBar from '@/components/FooterBar.vue'
</script>

<template>
  <div id="app">
    <NavBar />

    <main class="nav-offset">
      <router-view />
    </main>

    <FooterBar />
  </div>
</template>

<style>
#app {
  min-height: 100vh;
}
</style>
