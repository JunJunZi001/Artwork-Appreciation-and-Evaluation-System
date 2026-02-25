<template>
  <div class="dashboard-container">
    <el-container class="main-container">
      <el-aside width="300px" class="fixed-aside">
        <el-menu class="el-menu-vertical" :router="true">
          <el-menu-item index="/dashboard/ai-analysis">
            <el-icon><cpu /></el-icon>
            <span>Artwork Analysis by AI</span>
          </el-menu-item>
          <el-menu-item index="/dashboard/evaluation">
            <el-icon><data-analysis /></el-icon>
            <span>Independent Analysis Evaluation</span>
          </el-menu-item>
          <el-menu-item index="/dashboard/history">
            <el-icon><document /></el-icon>
            <span>View History</span>
          </el-menu-item>
        </el-menu>
      </el-aside>
      <el-container class="content-container">
        <el-header class="fixed-header">
          <div class="header-content">
            <h2>User Dashboard</h2>
            <div class="user-info">
              <el-dropdown trigger="click" @visible-change="isDropdownVisible = $event" class="dropdown-with-animation">
                <span class="el-dropdown-link">
                  <el-avatar :size="32" :icon="User" class="user-avatar" />
                  {{ userStore.user?.username }}
                </span>
                <template #dropdown>
                  <el-dropdown-menu>
                    <div class="dropdown-user-info">
                      <el-avatar :size="64" :icon="User" />
                      <div class="dropdown-profile-info">
                        <h3>{{ userStore.user?.username }}</h3>
                        <p>Registration Time: {{ new Date().toLocaleDateString() }}</p>
                      </div>
                    </div>
                    <el-dropdown-item @click="handleLogout" divided>
                      <el-icon><switch-button /></el-icon>
                      Logout
                    </el-dropdown-item>
                  </el-dropdown-menu>
                </template>
              </el-dropdown>
            </div>
          </div>
        </el-header>
        <el-main class="scrollable-main">
          <router-view v-slot="{ Component }">
            <transition name="fade" mode="out-in">
              <component :is="Component" />
            </transition>
          </router-view>
        </el-main>
      </el-container>
    </el-container>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useUserStore } from '../stores/user'
import { User, ArrowDown, ArrowUp, SwitchButton, Document, Guide, Cpu, DataAnalysis } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'

const router = useRouter()
const route = useRoute()
const userStore = useUserStore()
const isDropdownVisible = ref(false)

onMounted(() => {
  // If user directly accesses /dashboard path, automatically redirect to AI analysis page
  if (route.path === '/dashboard') {
    router.push('/dashboard/ai-analysis')
  }
})

const toggleInfo = () => {
  isInfoVisible.value = !isInfoVisible.value
}

const handleLogout = () => {
  userStore.logout()
  ElMessage.success('Logged out successfully')
  router.push('/login')
}
</script>

<style scoped>
.dashboard-container {
  min-height: 100vh;
  background-color: #f5f7fa;
  display: flex;
  padding: 0;
  overflow: hidden;
}

.main-container {
  flex: 1;
  position: relative;
  height: 100vh;
  overflow: hidden;
}

.fixed-aside {
  position: fixed;
  height: 100vh;
  background-color: #d3d3d3;
  z-index: 2;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.content-container {
  margin-left: 300px;
  display: flex;
  flex-direction: column;
  height: 100vh;
}

.fixed-header {
  position: fixed;
  width: calc(100% - 300px);
  z-index: 1;
  background-color: #a6d4fa;
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.1);
}

.scrollable-main {
  margin-top: 60px;
  overflow-y: auto;
  height: calc(100vh - 60px);
  background-color: #f5f7fa;
  padding: 20px;
}

.fixed-aside {
  background-color: #d3d3d3;
  border-right: 1px solid #e6e6e6;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  height: 100vh;
  padding: 0;
  border-radius: 0;
  position: fixed;
  left: 0;
  top: 0;
  bottom: 0;
  z-index: 10;
  display: flex;
  align-items: center;
  justify-content: center;
}

.content-container {
  margin-left: 300px;
  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.el-menu-vertical {
  border-right: none;
  padding: 5px;
  width: 100%;
  background-color: #d3d3d3;
}

:deep(.el-menu-item.is-active) {
  color: #000 !important;
}

:deep(.el-menu-item.is-active span) {
  color: #000 !important;
}

.el-menu-item {
  height: 80px;
  line-height: 60px;
  margin: 20px 0;
  border-radius: 8px;
  transition: all 0.3s ease;

  &:hover {
    background-color: #acc6f9;
  }
}

.fixed-header {
  background-color: #c4ebfe;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  padding: 0 30px;
  position: fixed;
  top: 0;
  left: 300px;
  right: 0;
  z-index: 10;
}

.header-content {
  height: 70px;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.scrollable-main {
  padding: 90px 40px 40px;
  flex: 1;
  overflow-y: auto;
}

.user-info {
  display: flex;
  align-items: center;
  gap: 15px;
}

.fade-enter-active,
.fade-leave-active {
  transition: opacity 0.3s ease;
}

.fade-enter-from,
.fade-leave-to {
  opacity: 0;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;

  .info-toggle-btn {
    font-size: 16px;
    padding: 0;
    display: flex;
    align-items: center;
    gap: 8px;
  }
}

.user-profile {
  display: flex;
  gap: 20px;
  align-items: center;
  padding: 20px 0;
}

.profile-info {
  h3 {
    margin: 0 0 10px 0;
  }
  p {
    margin: 5px 0;
    color: #666;
  }
}
.el-dropdown-link {
  cursor: pointer;
  display: flex;
  align-items: center;
  gap: 8px;
  color: #409EFF;
  padding: 8px 12px;
  border-radius: 4px;
  transition: all 0.3s ease;

  &:hover {
    background-color: #ecf5ff;
  }

  &:active {
    background-color: #d9ecff;
    transform: scale(0.98);
  }
}

.dropdown-with-animation {
  .el-dropdown-menu {
    transform-origin: top;
    animation: dropdown-in 0.2s ease-out;
  }
}

@keyframes dropdown-in {
  from {
    opacity: 0;
    transform: scaleY(0.8);
  }
  to {
    opacity: 1;
    transform: scaleY(1);
  }
}

.dropdown-user-info {
  padding: 16px;
  border-bottom: 1px solid #ebeef5;
  
  .dropdown-profile-info {
    margin-top: 12px;
    text-align: center;
    
    h3 {
      margin: 0 0 8px 0;
      font-size: 16px;
      color: #303133;
    }
    
    p {
      margin: 0;
      font-size: 14px;
      color: #909399;
    }
  }
  
  .el-avatar {
    display: block;
    margin: 0 auto;
  }
}
</style>