<template>
    <div class="content-Login">
        <img class="image-Login" src="../gaya/aset/image-Login.png" alt="Login Image" />
        <div class="kotak-Login">
            <h2 class="title-Login">Masuk ke akun anda!</h2>
            
            <!-- INPUT IDENTITY (Email / No HP) -->
            <input 
                class="input-Login" 
                type="text" 
                v-model="loginData.identity" 
                placeholder="Email/Nomor Telepon" 
            />
            
            <!-- INPUT PASSWORD -->
            <input 
                class="input-Login" 
                type="password" 
                v-model="loginData.password" 
                placeholder="Password" 
                @keyup.enter="handleLogin" 
            />
            
            <button class="tombol-Login" @click="handleLogin" :disabled="isLoading">
                {{ isLoading ? 'Memproses...' : 'Masuk' }}
            </button>

            <!-- OPSI DAFTAR -->
            <div class="opsi-daftar">
                <span>Belum punya akun?</span>
                <button class="tombol-Signup" @click="keHalamanDaftar">Daftar Sekarang</button>
            </div>

        </div>
    </div>
</template>

<script setup>
    import { reactive, ref } from 'vue'
    import { useRouter } from 'vue-router'
    import axios from 'axios'
    
    // Import Gaya
    import '../gaya/login.scss'

    const router = useRouter()
    const isLoading = ref(false)

    // Data form login
    const loginData = reactive({
        identity: '', // Backend "controller.go" baris 64 menangkap json:"identity"
        password: ''
    })

    const keHalamanDaftar = () => {
        router.push('/signup')
    }

    const handleLogin = async () => {
        if (!loginData.identity || !loginData.password) {
            alert("Mohon isi Email/No HP dan Password")
            return
        }

        isLoading.value = true

        try {
            // KIRIM REQUEST KE GO
            const response = await axios.post('http://localhost:8000/api/login', {
                identity: loginData.identity,
                password: loginData.password
            })

            console.log("Login Sukses:", response.data)

            // SIMPAN TOKEN (Penting!)
            // Token ini nanti dipakai untuk mengakses halaman dashboard
            localStorage.setItem('user_token', response.data.token)
            localStorage.setItem('user_info', JSON.stringify(response.data.user))

            alert("Login Berhasil!")
            
            // Redirect ke halaman utama (Home/Overview)
            router.push('/') // Pastikan Anda punya route '/home' di vue-router

        } catch (error) {
            console.error(error)
            const pesanError = error.response?.data?.error || "Login Gagal. Cek koneksi backend."
            alert(pesanError)
        } finally {
            isLoading.value = false
        }
    }
</script>

<style scoped>
    /* Tambahan CSS tetap sama seperti request awal Anda */
    .opsi-daftar {
        margin-top: 15px;
        font-size: 14px;
        text-align: center;
        display: flex;
        flex-direction: column;
        align-items: center;
        gap: 5px;
        color: aliceblue;
    }

    .tombol-Signup {
        background-color: #233B5F ;
        border: 2px solid black;
        padding: 8px 16px;
        cursor: pointer;
        border-radius: 4px;
        transition: 0.3s;
        color: white;
    }

    .tombol-Signup:hover {
        background-color: #959ca3;
    }
</style>