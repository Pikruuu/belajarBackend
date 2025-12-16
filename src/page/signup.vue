<template>
  <div class="register-page">
    <div class="card">
      <div class="form-section">
        <h1>Get Started Now!</h1>

        <!-- Form Nama -->
        <div class="field">
          <label>Nama</label>
          <input 
            type="text" 
            v-model="formData.name" 
            placeholder="Name" 
          />
        </div>

        <!-- Form Email -->
        <div class="field">
          <label>Email address</label>
          <input 
            type="email" 
            v-model="formData.email" 
            placeholder="@gmailaddress.com" 
          />
        </div>

        <!-- Form Handphone -->
        <div class="field">
          <label>Nomor Handphone</label>
          <input 
            type="text" 
            v-model="formData.phone" 
            placeholder="Masukkan Nomor Handphone" 
          />
        </div>

        <!-- Form Password -->
        <div class="field">
          <label>Password</label>
          <input 
            type="password" 
            v-model="formData.password" 
            placeholder="minimal 8 huruf" 
          />
        </div>

        <div class="terms">
          <input type="checkbox" id="terms" v-model="agreeTerms" />
          <label for="terms">Accept Terms of Service</label>
        </div>

        <!-- Ubah tombol jadi button dengan event click -->
        <button class="btn" @click="handleRegister" :disabled="isLoading">
            {{ isLoading ? 'Loading...' : 'Buat Akun' }}
        </button>
      </div>

      <div class="image-section">
        <div class="image-placeholder">#</div>
      </div>
    </div>
  </div>
</template>

<script setup>
    import { reactive, ref } from 'vue'
    import { useRouter } from 'vue-router'
    import axios from 'axios'
    
    // Import CSS
    import '../gaya/signup.scss' 

    const router = useRouter()
    const isLoading = ref(false)
    const agreeTerms = ref(false)

    // Reactive State untuk menampung data form
    const formData = reactive({
        name: '',
        email: '',
        phone: '',
        password: ''
    })

    const handleRegister = async () => {
        // 1. Validasi sederhana
        if (!agreeTerms.value) {
            alert("Harap setujui Terms of Service")
            return
        }
        if (!formData.name || !formData.email || !formData.phone || !formData.password) {
            alert("Semua kolom harus diisi!")
            return
        }

        isLoading.value = true

        try {
            // 2. Kirim data ke Backend GO
            // Backend mengharapkan JSON: { name, email, phone, password }
            const response = await axios.post('http://localhost:8000/api/signup', {
                name: formData.name,
                email: formData.email,
                phone: formData.phone,
                password: formData.password
            })

            // 3. Jika Sukses
            console.log("Response Backend:", response.data)
            alert("Pendaftaran Berhasil! Silakan Login.")
            
            // Redirect ke halaman login
            router.push('/login')

        } catch (error) {
            // 4. Handle Error (Misal: Email duplikat)
            console.error("Error Register:", error)
            const pesanError = error.response?.data?.error || "Terjadi kesalahan koneksi"
            alert("Gagal Daftar: " + pesanError)
        } finally {
            isLoading.value = false
        }
    }
</script>