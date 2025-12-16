<template>
  <footer class="footer">
    <div class="container">
      <!-- Logo -->
      <div class="footer-brand">
        <div class="brand-wrap">
          <img src="../gaya/aset/Logo.png" alt="logo" />
        </div>
      </div>
      
      <!-- colom company -->
      <div class="footer-col">
        <h4>Company</h4>
        <a href="#">About us</a>
        <a href="#">Blog</a>
        <a href="#">Contact</a>
      </div>

      <!-- Support -->
      <div class="footer-col">
        <h4>Support</h4>
        <a href="#">Help Center</a>
        <router-link to="/tos">Term of Service</router-link>
        <a href="#">Privacy Policy</a>
      </div>
    </div>
  </footer>
</template>

<script setup>
import '../gaya/footer.scss'
</script>
