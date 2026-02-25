<template>
  <div class="history-container">
    <el-card class="history-card">
      <template #header>
        <div class="card-header">
          <h2>Evaluation History</h2>
        </div>
      </template>
      <div class="history-content">
        <div v-if="loading" class="loading-container">
          <el-skeleton :rows="5" animated />
        </div>
        <div v-else-if="historyData.length === 0" class="empty-data">
          <el-empty description="No evaluation history found" />
        </div>
        <div v-else>
          <el-timeline>
            <el-timeline-item 
              v-for="(item, index) in formattedHistoryData" 
              :key="index"
              :timestamp="item.uploadTime"
              placement="top"
            >
              <el-card class="history-item-card">
                <div class="history-item-content">
                  <div class="history-image">
                    <el-image 
                      :src="item.imagePath" 
                      fit="contain"
                      :preview-src-list="[item.imagePath]"
                      class="artwork-image"
                    />
                  </div>
                  <div class="history-details">
                    <el-tabs type="border-card">
                      <el-tab-pane label="Your Analysis">
                        <div class="analysis-content">
                          <pre>{{ item.userAnalysis }}</pre>
                        </div>
                      </el-tab-pane>
                      <el-tab-pane label="AI Analysis">
                        <div class="analysis-content">
                          <div v-if="item.formattedAIAnalysis && item.formattedAIAnalysis.length > 0" class="formatted-analysis">
                            <div v-for="(analysisItem, idx) in item.formattedAIAnalysis" :key="idx" class="analysis-item">
                              <h4>{{ analysisItem.title }}</h4>
                              <p v-html="analysisItem.content"></p>
                            </div>
                          </div>
                          <pre v-else>{{ item.aiAnalysis }}</pre>
                        </div>
                      </el-tab-pane>
                    </el-tabs>
                  </div>
                </div>
              </el-card>
            </el-timeline-item>
          </el-timeline>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import axios from 'axios'

const historyData = ref([])
const loading = ref(true)
const formattedHistoryData = ref([])
const token = ref(localStorage.getItem('token'))

// Add authentication token to image path
const getAuthenticatedImageUrl = (imagePath) => {
  // Check if URL already contains query parameters
  const separator = imagePath.includes('?') ? '&' : '?'
  return `${imagePath}${separator}token=${token.value}`
}

// Format AI analysis results
const formatAIAnalysis = (output) => {
  if (!output) return []
  
  // Extract all key-value pair formatted content
  const keyValuePairs = output.match(/\b\w+\s*=\s*(?:'[^']*'|"[^"]*")/g)
  if (!keyValuePairs) return []
  
  return keyValuePairs.map(item => {
    // Split key and value
    const [key, ...valueParts] = item.split('=')
    // Remove quotes, trim spaces and backslashes from value
    let value = valueParts.join('=').trim().replace(/^'|'$/g, '').replace(/\\/g, '')
    
    // Process text wrapped in &&, convert it to bold highlighted HTML tags
    value = value.replace(/&&([^&]+)&&/g, '<span class="highlighted-text">$1</span>')
    
    // Replace underscores in key names with spaces and capitalize first letter
    const formattedKey = key.trim()
      .replace(/_/g, ' ')
      .replace(/\b\w/g, char => char.toUpperCase())
    return {
      title: formattedKey,
      content: value
    }
  })
}

const fetchHistory = async () => {
  try {
    loading.value = true
    const token = localStorage.getItem('token')
    const response = await axios.get('/api/evaluation/history', {
      headers: {
        'Authorization': `Bearer ${token}`
      }
    })
    if (response.data.success) {
      historyData.value = response.data.data
      // Process AI analysis results for each history record
      formattedHistoryData.value = historyData.value.map(item => ({
        ...item,
        imagePath: getAuthenticatedImageUrl(item.imagePath),
        formattedAIAnalysis: formatAIAnalysis(item.aiAnalysis)
      }))
    } else {
      console.error('Failed to fetch history:', response.data.message)
    }
  } catch (error) {
    console.error('Failed to fetch history:', error)
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  fetchHistory()
})
</script>

<style scoped>
.history-container {
  padding: 20px;
}

.history-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.history-content {
  padding: 20px 0;
}

.history-item-card {
  margin-bottom: 20px;
}

.history-item-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

@media (min-width: 768px) {
  .history-item-content {
    flex-direction: row;
  }
}

.history-image {
  flex: 1;
  display: flex;
  justify-content: center;
  align-items: flex-start;
}

.artwork-image {
  max-width: 100%;
  max-height: 300px;
  object-fit: contain;
  border-radius: 4px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.history-details {
  flex: 2;
}

.analysis-content {
  padding: 10px;
  max-height: 300px;
  overflow-y: auto;
}

.analysis-content pre {
  white-space: pre-wrap;
  word-break: break-word;
  font-family: inherit;
  margin: 0;
}

.formatted-analysis {
  padding: 10px;
}

.analysis-item {
  margin: 15px 0;
}

.analysis-item h4 {
  color: #409EFF;
  margin-bottom: 10px;
}

.analysis-item p {
  color: #606266;
  line-height: 1.6;
}

.highlighted-text {
  font-weight: bold;
  color: #409EFF;
  background-color: rgba(64, 158, 255, 0.1);
  padding: 0 4px;
  border-radius: 3px;
}

.loading-container {
  padding: 20px;
}

.empty-data {
  padding: 40px 0;
  text-align: center;
}
</style>