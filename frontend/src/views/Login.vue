<template>
  <div class="login-container">
    <h1 class="system-title el-text--large">Art Style Recognition System Based on Deep Learning</h1>
    <el-card class="login-card">
      <template #header>
        <h2>Login</h2>
      </template>
      <el-form :model="loginForm" @submit.prevent="handleLogin">
        <el-form-item>
          <el-input v-model="loginForm.username" placeholder="Username" prefix-icon="User" />
        </el-form-item>
        <el-form-item>
          <el-input v-model="loginForm.password" type="password" placeholder="Password" prefix-icon="Lock" show-password />
        </el-form-item>
        <el-form-item>
          <el-button type="primary" native-type="submit" :loading="loading" class="login-button">Login</el-button>
        </el-form-item>
        <div class="register-link">
          Don't have an account? <router-link to="/register">Register now</router-link>
        </div>
      </el-form>
    </el-card>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useUserStore } from '../stores/user'
import { User, Lock } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

const router = useRouter()
const userStore = useUserStore()
const loading = ref(false)
const loginForm = ref({
  username: '',
  password: ''
})

const handleLogin = async () => {
  if (!loginForm.value.username || !loginForm.value.password) {
    ElMessage.warning('Please enter username and password')
    return
  }
  loading.value = true
  try {
    const response = await fetch('http://localhost:8080/login', {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        user_name: loginForm.value.username,
        password: loginForm.value.password
      })
    })
    const data = await response.json()
    if (!response.ok) {
      if (response.status === 401) {
        if (data.error === 'User does not exist') {
          ElMessage.error('Wrong username or password.')
          setTimeout(() => router.push('/register'), 2000)
        } else if (data.error === 'Incorrect password') {
          ElMessage.error('Wrong username or password.')
        } else {
          ElMessage.error(data.error || 'Login failed')
        }
      } else {
        ElMessage.error(data.error || 'Login failed')
      }
      return
    }
    userStore.setToken(data.token)
    userStore.setUser(data.user)
    ElMessage.success('Login successful')
    router.push('/dashboard')
  } catch (error) {
    ElMessage.error('Network error, please try again later')
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-container {
  height: 100vh;
  display: flex;
  flex-direction: column;
  justify-content: flex-start;
  align-items: center;
  padding-top: 80px;
}

.system-title {
  font-size: 32px;
  color: #2c3e50;
  margin-bottom: 30px;
  text-align: center;
  font-weight: 700;
  text-shadow: 2px 2px 4px rgba(0, 0, 0, 0.2);
}

@keyframes titleGlow {
  from {
    text-shadow: 2px 2px 4px rgba(0, 0, 0, 0.2),
                -1px -1px 0 rgba(255, 255, 255, 0.3);
  }
  to {
    text-shadow: 3px 3px 6px rgba(0, 0, 0, 0.3),
                -2px -2px 0 rgba(255, 255, 255, 0.4);
  }
}

.login-card {
  width: 400px;
}

.login-button {
  width: 100%;
}

.register-link {
  text-align: center;
  margin-top: 15px;
}

.register-link a {
  color: #409eff;
  text-decoration: none;
}
</style>