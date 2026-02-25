<template>
  <div class="evaluation-container">
    <el-card class="evaluation-card">
      <template #header>
        <div class="card-header">
          <h2>Independent Analysis Evaluation</h2>
        </div>
      </template>
      <div class="evaluation-content">
        <p>Here, you can independently complete artwork analysis and receive evaluation feedback:</p>
        <div class="evaluation-steps">
          <el-steps :active="currentView === 'upload' ? 1 : (currentView === 'processing' ? 2 : 3)" finish-status="success">
            <el-step title="Upload Artwork" description="Select artwork for analysis" />
            <el-step title="Independent Analysis" description="Complete analysis according to guidelines" />
            <el-step title="Get Evaluation" description="System evaluates your analysis" />
          </el-steps>
        </div>
        <!-- Upload and Analysis Interface -->
        <div v-if="currentView === 'upload'">
          <div v-if="!file" class="upload-section">
            <el-upload
              class="upload-demo"
              drag
              action="#"
              :auto-upload="false"
              :show-file-list="false"
              :on-change="handleFileChange"
              :class="{ 'upload-success': file }"
              accept=".jpg,.jpeg,.png"
            >
              <el-icon class="el-icon--upload"><upload-filled /></el-icon>
              <div class="el-upload__text">
                Drag files here, or <em>click to upload</em>
              </div>
            </el-upload>
          </div>
          <div v-if="file" class="image-preview">
            <div class="image-preview-container">
              <el-image
                :src="previewImageUrl"
                fit="cover"
                class="preview-image"
                :preview-src-list="[previewImageUrl]"
                :preview-teleported="true"
                :preview-options="{ zoomRate: 1, closeOnPressEscape: true, maskClosable: true, controls: false }"
              />
              <el-button type="primary" plain @click="resetUpload" class="return-button">Return to Upload</el-button>
            </div>
          </div>
          <div class="analysis-form">
            <el-form label-position="top">
              <el-form-item label="Content Description">
                <el-input v-model="formData.contentDescription" type="textarea" rows="4" placeholder="Please describe the content of the artwork..." />
              </el-form-item>
              <el-form-item label="Color Tone">
                <el-input v-model="formData.colorTone" type="textarea" rows="4" placeholder="Please describe the color tone of the artwork..." />
              </el-form-item>
              <el-form-item label="Painting Techniques">
                <el-input v-model="formData.paintingTechniques" type="textarea" rows="4" placeholder="Please describe the painting techniques used in the artwork..." />
              </el-form-item>
              <el-form-item label="Emotional Expression">
                <el-input v-model="formData.emotionalExpression" type="textarea" rows="4" placeholder="Please describe the emotional expression of the artwork..." />
              </el-form-item>
              <el-form-item label="Composition Analysis">
                <el-input v-model="formData.compositionAnalysis" type="textarea" rows="4" placeholder="Please analyze the composition of the artwork..." />
              </el-form-item>
              <el-form-item label="Historical Cultural Background">
                <el-input v-model="formData.historicalCulturalBackground" type="textarea" rows="4" placeholder="Please describe the historical and cultural background of the artwork..." />
              </el-form-item>
              <el-form-item label="Art Style Prediction">
                <el-input v-model="formData.artStylePrediction" type="textarea" rows="4" placeholder="Please predict the art style of the artwork..." />
              </el-form-item>
              <el-form-item>
                <el-button type="primary" size="large" style="width: 100%" @click="submitAnalysis">Submit Analysis</el-button>
              </el-form-item>
            </el-form>
          </div>
        </div>
        
        <!-- Processing Interface -->
        <div v-if="currentView === 'processing'" class="processing-section">
          <div class="processing-content">
            <el-icon class="processing-icon"><loading /></el-icon>
            <h3>Processing your analysis...</h3>
            <p>Our system is evaluating your artwork analysis, please wait...</p>
          </div>
        </div>
        
        <!-- Result Interface -->
        <div v-if="currentView === 'result'" class="analysis-result">
          <h3>Evaluation Results</h3>
          <el-card class="analysis-card">
            <div class="analysis-card-content">
              <div class="comparison-result">
                <pre>{{ comparisonResult }}</pre>
              </div>
            </div>
          </el-card>
          <div class="result-actions">
            <el-button type="primary" @click="resetView">Analyze New Artwork</el-button>
          </div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { UploadFilled, Loading } from '@element-plus/icons-vue'
import { ElMessage } from 'element-plus'
import axios from 'axios'
import { useEvaluationStore } from '../stores/evaluation'

const evaluationStore = useEvaluationStore()
const file = ref(null)
const previewImageUrl = ref('')
const currentView = ref(evaluationStore.currentView || 'upload')
const comparisonResult = ref(evaluationStore.comparisonResult || '')
const formData = ref(evaluationStore.formData || {
  contentDescription: '',
  colorTone: '',
  paintingTechniques: '',
  emotionalExpression: '',
  compositionAnalysis: '',
  historicalCulturalBackground: '',
  artStylePrediction: ''
})

const handleFileChange = (uploadFile) => {
  file.value = uploadFile.raw
  previewImageUrl.value = URL.createObjectURL(uploadFile.raw)
  ElMessage.success('Upload success.')
}

const resetUpload = () => {
  file.value = null
  previewImageUrl.value = ''
  formData.value = {
    contentDescription: '',
    colorTone: '',
    paintingTechniques: '',
    emotionalExpression: '',
    compositionAnalysis: '',
    historicalCulturalBackground: '',
    artStylePrediction: ''
  }
}

// Reset view to upload state
const resetView = () => {
  currentView.value = 'upload'
  comparisonResult.value = ''
  evaluationStore.clearEvaluationResult()
  resetUpload()
}

const submitAnalysis = async () => {
  if (!file.value) {
    ElMessage.error('Please upload an image of the artwork.')
    return
  }

  // Switch to processing interface
  currentView.value = 'processing'

  const form = new FormData()
  form.append('file', file.value)
  form.append('analysis', 
    `Content Description: ${formData.value.contentDescription}\nColor Tone: ${formData.value.colorTone}\nPainting Techniques: ${formData.value.paintingTechniques}\nEmotional Expression: ${formData.value.emotionalExpression}\nComposition Analysis: ${formData.value.compositionAnalysis}\nHistorical Cultural Background: ${formData.value.historicalCulturalBackground}\nArt Style Prediction: ${formData.value.artStylePrediction}`
  )

  try {
    const token = localStorage.getItem('token')
    const response = await axios.post('/api/evaluation/upload', form, {
      headers: {
        'Content-Type': 'multipart/form-data',
        'Authorization': `Bearer ${token}`
      }
    })
    
    if (response.data.success) {
      ElMessage.success('Analysis submission successful.')
      // Save comparison result
      if (response.data.comparison_result) {
        comparisonResult.value = response.data.comparison_result
        evaluationStore.setEvaluationResult({
          comparisonResult: response.data.comparison_result,
          currentView: 'result',
          formData: formData.value
        })
        localStorage.setItem('evaluationResult', response.data.comparison_result)
        // Switch to result interface
        currentView.value = 'result'
      } else {
        ElMessage.warning('The evaluation completed, but no comparison results were returned.')
        currentView.value = 'upload'
      }
    } else {
      ElMessage.error(response.data.message)
      currentView.value = 'upload' // Return to upload interface when error occurs
    }
  } catch (error) {
    ElMessage.error('Submission failed: ' + error.message)
    currentView.value = 'upload' // Return to upload interface when error occurs
  }
}
onMounted(() => {
  if (evaluationStore.comparisonResult) {
    currentView.value = evaluationStore.currentView
    comparisonResult.value = evaluationStore.comparisonResult
    formData.value = evaluationStore.formData
  }
});

watch(() => currentView.value, (newVal) => {
  evaluationStore.setCurrentView(newVal)
})

watch(() => formData.value, (newVal) => {
  evaluationStore.setFormData(newVal)
}, { deep: true })

</script>

<style scoped>
.evaluation-container {
  padding: 20px;
}

.evaluation-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.evaluation-content {
  padding: 20px 0;
}

.evaluation-steps {
  margin: 30px 0;
}

.upload-section {
  margin: 30px 0;
  text-align: center;
}

.upload-demo {
  border: 2px dashed #409EFF;
  border-radius: 8px;
  padding: 20px;
  transition: all 0.3s ease;
}

.upload-demo:hover {
  border-color: #79bbff;
  background-color: #f5f7fa;
}

.upload-success {
  border-color: #67c23a !important;
  background-color: #f0f9eb !important;
}

.upload-success .el-icon--upload {
  color: #67c23a !important;
}

.upload-success .el-upload__text em {
  color: #67c23a !important;
}

.el-icon--upload {
  font-size: 48px;
  color: #409EFF;
  margin-bottom: 10px;
}

.el-upload__text {
  color: #606266;
  font-size: 14px;
  text-align: center;
}

.el-upload__text em {
  color: #409EFF;
  font-style: normal;
}

.analysis-form {
  margin-top: 30px;
}

.el-form-item {
  margin-bottom: 25px;
}

.image-preview-container {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 20px;
}

.preview-image {
  max-width: 200px;
  max-height: 200px;
  object-fit: contain;
  margin: 0 auto;
  transition: transform 0.3s ease;
}

.preview-image:hover {
  transform: scale(1.2);
  cursor: pointer;
}

.return-button {
  margin-top: 20px;
}

/* Processing Interface Style */
.processing-section {
  display: flex;
  justify-content: center;
  align-items: center;
  min-height: 300px;
}

.processing-content {
  text-align: center;
  padding: 30px;
  background-color: #f8f9fa;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.05);
}

.processing-icon {
  font-size: 48px;
  color: #409EFF;
  animation: rotate 2s linear infinite;
}

@keyframes rotate {
  from { transform: rotate(0deg); }
  to { transform: rotate(360deg); }
}

.processing-content h3 {
  margin: 20px 0 10px;
  color: #303133;
}

.processing-content p {
  color: #606266;
}

/* Result Interface Style */
.analysis-result {
  margin-top: 30px;
}

.analysis-result h3 {
  margin-bottom: 20px;
  color: #303133;
}

.analysis-card {
  margin-bottom: 20px;
}

.analysis-card-content {
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 4px;
}

.analysis-card-content h4 {
  color: #409EFF;
  margin-bottom: 15px;
}

.comparison-result {
  background-color: #fff;
  padding: 15px;
  border-radius: 4px;
  border: 1px solid #ebeef5;
  font-size: 17px;
}

.comparison-result pre {
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
  font-family: monospace;
  color: #606266;
  line-height: 1.6;
}

.result-actions {
  margin-top: 20px;
  text-align: center;
}
</style>