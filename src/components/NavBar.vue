<template>
  <nav class="site-nav">
    <img class="logo-Navbar" src="../gaya/aset/Logo.png" alt="Logo" />
    <h1 class="brand">VoxSight AI</h1>

    <div class="menu-container">
      <router-link to="/" exact-active-class="active">Home</router-link>
      <router-link to="/about" exact-active-class="active">About</router-link>
      <router-link to="/feature" exact-active-class="active">Product</router-link>
      <router-link to="/login" exact-active-class="active">Login</router-link>
      <router-link to="/contact" exact-active-class="active">Contact</router-link>
      <router-link to="/helpcenter" exact-active-class="active">Help</router-link>
    </div>
  </nav>
</template>

<script setup lang="ts">
import '../gaya/NavBar.scss'
</script>
