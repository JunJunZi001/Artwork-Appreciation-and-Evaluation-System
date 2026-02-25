<template>
  <div class="ai-analysis-container">
    <div class="main-content">
        <el-card class="ai-analysis-card">
          <template #header>
            <div class="card-header">
              <h2>AI Artwork Analysis</h2>
            </div>
          </template>
          <div class="ai-analysis-content">
            <!-- Art Style Gallery -->
            <div class="art-style-gallery">
              <h3>Introduction to Art Styles</h3>
              <p class="gallery-intro">Explore different art styles by clicking on the images below</p>
              <div class="style-carousel-container">
                <div class="carousel-arrow carousel-arrow-left" @click="scrollCarousel('left')">
                  <el-icon><arrow-left /></el-icon>
                </div>
                <div class="style-carousel" ref="styleCarousel">
                  <div 
                    v-for="(style, index) in artStyles" 
                    :key="index" 
                    class="style-carousel-item"
                  >
                    <div class="style-image-container" @click="showStyleDetail(index)">
                      <el-image 
                        v-if="style.images && style.images.length > 0"
                        :src="style.images[0]" 
                        fit="cover"
                        class="carousel-style-image"
                      />
                      <div class="style-name-label">{{ style.name }}</div>
                    </div>
                  </div>
                </div>
                <div class="carousel-arrow carousel-arrow-right" @click="scrollCarousel('right')">
                  <el-icon><arrow-right /></el-icon>
                </div>
              </div>
              
              <!-- Art Style Detail Dialog -->
              <el-dialog
                v-model="showStyleDetailDialog"
                :title="selectedStyle ? selectedStyle.name : 'Art Style Detail'"
                width="80%"
                class="style-detail-dialog"
                :close-on-click-modal="true"
                :show-close="false"
                :modal-append-to-body="false"
              >
                <div v-if="selectedStyle" class="style-detail-content">
                  <div class="style-images-grid">
                    <el-image 
                      v-for="(image, imageIndex) in selectedStyle.images" 
                      :key="imageIndex"
                      :src="image" 
                      fit="cover"
                      class="detail-style-image"
                      :preview-src-list="selectedStyle.images"
                      :initial-index="imageIndex"
                      :preview-options="{ zoom: true, closeOnPressEscape: true, zIndex: 3000, teleported: true, hideOnClickModal: true, controls: false }"
                      :preview-teleported="true"
                    />
                  </div>
                  <div class="style-description-detail">
                    <div v-for="(text, key) in selectedStyle.description" :key="key" class="description-detail-item">
                      <h4>{{ key }}:</h4>
                      <p>{{ text }}</p>
                    </div>
                  </div>
                </div>
              </el-dialog>
            </div>

            <!-- Upload Interface -->
            <div v-if="currentView === 'upload'" class="upload-section">
              <el-upload
                class="upload-demo"
                drag
                action="#"
                :auto-upload="true"
                :show-file-list="true"
                :http-request="handleUpload"
                accept=".jpg,.jpeg,.png"
              >
                <el-icon class="el-icon--upload"><upload-filled /></el-icon>
                <div class="el-upload__text">
                  Drag files here, or <em>click to upload</em>
                </div>
              </el-upload>
            </div>

            <!-- Processing Interface -->
            <div v-if="currentView === 'processing'" class="processing-section">
              <div class="processing-content">
                <el-icon class="processing-icon"><loading /></el-icon>
                <h3>Processing your image...</h3>
                <p>Our AI is analyzing your uploaded artwork, please wait...</p>
              </div>
            </div>

            <!-- Analysis Results Display Area -->
            <div v-if="currentView === 'result'" class="analysis-result">
              <h3>Analysis Results</h3>
              <!-- Combined Analysis Results -->
              <el-card class="analysis-card">
                <div class="analysis-card-content combined-analysis">
                  <div class="gemma3output-analysis">
                    <el-card v-if="formattedGemma3OutputAnalysis.length > 0" class="gemma3output-card">
                      <div v-for="(item, index) in formattedGemma3OutputAnalysis" :key="index" class="gemma3output-item">
                        <h4>{{ item.title }}</h4>
                        <p v-html="item.content"></p>
                      </div>
                    </el-card>
                    <el-empty v-else description="No ollama_gemma3 analysis available" />
                  </div>
                  <div class="style-analysis">
                    <div id="styleAnalysisChart" class="chart-container"></div>
                  </div>
                </div>
              </el-card>
              <div class="result-actions">
                <el-button type="primary" @click="resetView">Analyze New Image</el-button>
              </div>
            </div>
          </div>
        </el-card>
      </div>
    
    <!-- Analysis Learning Button in Bottom Right -->
    <el-button 
      class="learn-analysis-btn" 
      type="primary" 
      @click="showAnalysisTips = true"
      icon="QuestionFilled"
      round
    >
      Learn how to analyze artwork
    </el-button>
    
    <!-- Analysis Tips Dialog -->
    <el-dialog
      v-model="showAnalysisTips"
      title="Art Analysis Guide"
      width="80%"
      class="analysis-tips-dialog"
    >
      <div class="how-to-analyze-container">
        <!-- Introduction Card -->
        <el-card class="analyze-card">
          <template #header>
            <div class="card-header">
              <h2>Welcome to Art Analysis</h2>
            </div>
          </template>
          <div class="analyze-content">
            <div class="analysis-section intro-section">
              <p class="intro-text">Here we provide a systematic methodology for analyzing any artist's paintings. Based on this, you can become an excellent art connoisseur.</p>
            </div>
          </div>
        </el-card>

        <!-- General Analysis Methods Card -->
        <el-card class="analyze-card">
          <template #header>
            <div class="card-header">
              <h2>Art Analysis Methods</h2>
            </div>
          </template>
          <div class="analyze-content">
            <div v-for="(section, index) in analysisSections" :key="index" class="analysis-section">
              <h3>{{ section.title }}</h3>
              <p>{{ section.content }}</p>
            </div>
          </div>
        </el-card>

        <!-- Specific Example Analysis Card -->
        <el-card class="analyze-card">
          <template #header>
            <div class="card-header">
              <h2>Example Analysis</h2>
            </div>
          </template>
          <div class="analyze-content">
            <div class="example-image">
              <el-image :src="'/src/assets/Specific painting.jpg'" fit="contain" />
            </div>
            <div v-for="(section, index) in exampleSections" :key="index" class="analysis-section">
              <h3>{{ section.title }}</h3>
              <p>{{ section.content }}</p>
              <div v-if="section.chart" id="exampleStyleChart" class="chart-container"></div>
            </div>
          </div>
        </el-card>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { UploadFilled, Loading, QuestionFilled, ArrowLeft, ArrowRight } from '@element-plus/icons-vue'
import { ref, onMounted, onUnmounted, watch } from 'vue'
import { ElMessage } from 'element-plus'
import * as echarts from 'echarts'
import { useAnalysisStore } from '../stores/analysis'

// Page Control
// Tab control removed because it's no longer needed
// Control analysis tips dialog display
const showAnalysisTips = ref(false)

// AI Analysis Related Variables
const analysisStore = useAnalysisStore()
const analysisResult = ref(analysisStore.analysisResult)
const currentView = ref('upload') // Default display upload interface
const formattedGemma3OutputAnalysis = ref([])
let styleChart = null
let exampleChart = null

// Art Style Related Variables
const artStyles = ref([])
const styleCarousel = ref(null)
const showStyleDetailDialog = ref(false) // Control art style detail dialog display
const selectedStyle = ref(null) // Currently selected art style

// Display Art Style Details
const showStyleDetail = (index) => {
  selectedStyle.value = artStyles.value[index]
  showStyleDetailDialog.value = true
}

// Carousel Scrolling Control
const scrollCarousel = (direction) => {
  if (!styleCarousel.value) return
  
  const scrollAmount = 300 // Scrolling distance each time
  const currentScroll = styleCarousel.value.scrollLeft
  
  // Use animation effect for scrolling
  styleCarousel.value.scrollTo({
    left: direction === 'left' ? currentScroll - scrollAmount : currentScroll + scrollAmount,
    behavior: 'smooth'
  })
}

// Analysis Tips Related Variables
const analysisSections = ref([
  {
    title: '1. Content Description',
    content: 'Observe the main elements of the artwork (figures, objects, landscapes, etc.), identify specific scenes or settings, and analyze whether the work tells a story or conveys a specific context.'
  },
  {
    title: '2. Color Scheme',
    content: 'List the main colors used and their combinations, examine whether the colors are bright, dark, warm, or cool, and how they affect the overall mood of the work. Observe whether colors create contrast or harmony, and if they emphasize certain areas.'
  },
  {
    title: '3. Painting Technique',
    content: 'Identify the artistic techniques used (oil, watercolor, acrylic, etc.), analyze the medium and surface used by the artist (canvas, paper, etc.), and consider how the chosen technique helps express the artist\'s intent.'
  },
  {
    title: '4. Emotional Expression',
    content: 'Consider the emotions evoked by the artwork, such as joy, sadness, tranquility, or excitement. Analyze how images and colors create specific atmospheres, and consider possible viewer reactions and connections the work might inspire.'
  },
  {
    title: '5. Composition Analysis',
    content: 'Observe the overall layout, including the arrangement of elements, balance, and symmetry. Identify the visual center of the artwork and how it guides the viewer\'s gaze. Analyze whether the work has a flat layout or conveys a sense of depth.'
  },
  {
    title: '6. Historical and Cultural Context',
    content: 'Understand the historical period and social context in which the artwork was created. Consider how the cultural, political, or social movements of the time influenced the artist\'s creation, and analyze whether the work reflects specific artistic movements or popular styles.'
  },
  {
    title: '7. Style Analysis (Prediction)',
    content: 'Based on the artwork\'s visual characteristics, techniques, and historical context, predict and analyze its potential artistic style. Consider the unique features that align with specific art movements or styles, and examine how these elements contribute to the overall artistic expression.'
  }
])

const chartData = ref([
  { value: 91.9, name: 'Action painting' },
  { value: 5.1, name: 'Abstract Expressionism' },
  { value: 0.8, name: 'Color Field Painting' }
])

const exampleSections = ref([
  {
    title: '1. Content Description',
    content: 'This painting showcases dynamic abstract shapes and vibrant colors. Without a clearly defined subject matter, it allows for open interpretation. The composition evokes a sense of movement, presenting fluid forms that may suggest natural elements or emotional expression.'
  },
  {
    title: '2. Color Scheme',
    content: 'The color palette is bright and diverse, incorporating bold reds, greens, yellows, purples, and whites. These colors create an energetic atmosphere. The use of contrasting colors enhances visual interest, highlighting certain areas of the painting and inviting viewers to explore the entire canvas.'
  },
  {
    title: '3. Painting Technique',
    content: 'The artist employs mixed media techniques, likely featuring impasto characteristics through layered paint application to create texture. Distinctive brushstrokes are clearly visible, adding depth and dimension to the work. The choice of materials enhances the work\'s vibrancy and tactile quality.'
  },
  {
    title: '4. Emotional Expression',
    content: 'The painting conveys a sense of excitement and spontaneity. The chaotic arrangement of colors and forms may evoke feelings of joy or passion. The energy captured in the brushstrokes suggests movement, which can resonate with viewers on an emotional level, promoting interpretations of freedom and vitality.'
  },
  {
    title: '5. Composition Analysis',
    content: 'The composition is dynamic and visually engaging, with a mix of vertical and horizontal elements creating balance within chaos. The flow of lines and shapes guides the viewer\'s eye across the canvas, forming a coherent viewing experience. The absence of a central focal point emphasizes the interplay between all elements.'
  },
  {
    title: '6. Historical and Cultural Context',
    content: 'This painting likely belongs to the Abstract Expressionist movement of the mid-20th century, which emphasized personal expression and spontaneity. The movement responded to the socio-political turbulence of the time, allowing artists to explore both personal and universal themes. The bold color choices and abstract forms reflect the modernist cultural shift and liberation of artistic expression prevalent during that period.'
  },
  {
    title: '7. Style Analysis (Prediction)',
    chart: true
  }
])

// Process Art Style Data into Chart Format
const getStyleChartData = () => {
  if (!analysisResult.value || !analysisResult.value.vit_output) return []
  
  try {
    // Try to parse JSON string
    const styleData = typeof analysisResult.value.vit_output === 'string' 
      ? JSON.parse(analysisResult.value.vit_output) 
      : analysisResult.value.vit_output
    
    // Convert to format required by chart
    return styleData.map(item => ({
      value: parseFloat(item.probability.replace('%', '')),
      name: item.predicted_class
    }))
  } catch (error) {
    console.error('Error parsing style data:', error)
    return []
  }
}

// Reset view to upload state
const resetView = () => {
  currentView.value = 'upload'
  analysisResult.value = null
  analysisStore.clearAnalysisResult()
  if (styleChart) {
    styleChart.dispose()
    styleChart = null
  }
}

// Initialize Art Style Analysis Chart
const initStyleChart = () => {
  if (!analysisResult.value) return
  
  // Ensure DOM elements are rendered
  setTimeout(() => {
    const chartDom = document.getElementById('styleAnalysisChart')
    if (!chartDom) return
    
    // If chart already exists, destroy it first
    if (styleChart) {
      styleChart.dispose()
    }
    
    styleChart = echarts.init(chartDom)
    const chartData = getStyleChartData()
    
    const option = {
      tooltip: {
        trigger: 'item',
        formatter: '{b}: {c}%'
      },
      legend: {
        orient: 'vertical',
        right: '5%',
        top: 'middle',
        textStyle: {
          fontSize: 14
        },
        // Increase legend spacing to avoid overlap
        itemGap: 15
      },
      series: [
        {
          name: 'Art Style Analysis',
          type: 'pie',
          radius: '60%',
          center: ['40%', '50%'],
          data: chartData,
          // Add label configuration to avoid overlap
          label: {
            show: true,
            formatter: '{b}',
            position: 'outside',
            alignTo: 'edge',
            margin: 20,
            // Enable prevention of label overlap
            avoidLabelOverlap: true,
            // Label connection line
            lineStyle: {
              width: 1,
              type: 'solid'
            }
          },
          // Enable label layout optimization
          labelLayout: {
            hideOverlap: true
          },
          emphasis: {
            itemStyle: {
              shadowBlur: 10,
              shadowOffsetX: 0,
              shadowColor: 'rgba(0, 0, 0, 0.5)'
            }
          }
        }
      ]
    }
    
    styleChart.setOption(option)
  }, 100)
}

// Listen for result changes, initialize chart
watch(() => currentView.value, (newVal) => {
  if (newVal === 'result') {
    // Wait for DOM update before initializing chart
    setTimeout(() => {
      initStyleChart()
    }, 100)
  }
})

// Listen for analysis tips dialog display status, initialize example chart
watch(() => showAnalysisTips.value, (newVal) => {
  if (newVal) {
    // Wait for DOM update before initializing example chart
    setTimeout(() => {
      initExampleChart()
    }, 300)
  }
})

const handleUpload = async (options) => {
  const file = options.file
  
  // Validate file type
  const allowedTypes = ['image/jpeg', 'image/png', 'image/jpg']
  if (!file || !file.type || !allowedTypes.includes(file.type)) {
    ElMessage.error('Only jpg, jpeg and png image formats are supported')
    return false
  }

  // Validate file size (limit to 10MB)
  const maxSize = 10 * 1024 * 1024
  if (file.size > maxSize) {
    ElMessage.error('File size cannot exceed 10MB')
    return false
  }

  // Switch to processing interface
  currentView.value = 'processing'
  
  // Create FormData object
  const formData = new FormData()
  formData.append('file', file)

  try {
    const token = localStorage.getItem('token')
    if (!token) {
      ElMessage.error('Please login first')
      currentView.value = 'upload' // Return to upload interface when error occurs
      return false
    }

    const response = await fetch('/api/upload/image', {
      method: 'POST',
      body: formData,
      headers: {
        'Authorization': `Bearer ${token}`
      }
    })
    if (!response.ok) {
      throw new Error(`HTTP error! status: ${response.status}`)
    }
    const result = await response.json()

    if (result.success) {
      ElMessage.success('Image uploaded successfully')
      if (result.analysis) {
        try {
          const parsedResult = JSON.parse(result.analysis)
          analysisResult.value = parsedResult
          analysisStore.setAnalysisResult(parsedResult)
          // Switch to result interface
          currentView.value = 'result'
        } catch (error) {
          ElMessage.error('Failed to parse analysis results')
          currentView.value = 'upload' // Return to upload interface when error occurs
          return false
        }
      } else {
        ElMessage.error(result.message || 'Upload failed')
        currentView.value = 'upload' // Return to upload interface when error occurs
        return false
      }
    } else {
      ElMessage.error(result.message || 'Upload failed')
      currentView.value = 'upload' // Return to upload interface when error occurs
      return false
    }
  } catch (error) {
    console.error('Upload error:', error)
    ElMessage.error(error.message || 'An error occurred during upload')
    currentView.value = 'upload' // Return to upload interface when error occurs
    return false
  }
}
// Format Emotional Analysis Results
const formatGemma3OutputAnalysis = (output) => {
  if (!output) return []
  
  // Extract all key-value pair formatted content
  const keyValuePairs = output.match(/\b\w+\s*=\s*(?:'[^']*'|"[^"]*")/g)
  if (!keyValuePairs) return []
  
  const result = keyValuePairs.map(item => {
    // Split key and value
    const [key, ...valueParts] = item.split('=')
    // Remove quotes and trim spaces from value
    let value = valueParts.join('=').trim().replace(/^'|'$/g, '').replace(/^"|"$/g, '')
    
    // Highlight keywords
    value = value.replace(/&([^&]+)&/g, '<span style="font-weight:bold;color:red;">$1</span>')
    
    
    
    // Replace underscores in key names with spaces and capitalize first letter
    const formattedKey = key.trim()
      .replace(/_/g, ' ')
      .replace(/\b\w/g, char => char.toUpperCase())

    return {
      title: formattedKey,
      content: value
    }

  })
  
  return result
}


watch(() => analysisResult.value, (newVal) => {
  if (!newVal) {
    formattedGemma3OutputAnalysis.value = [];
    return;
  }
  if (newVal.ollama_output) {
    formattedGemma3OutputAnalysis.value = formatGemma3OutputAnalysis(newVal.ollama_output)

  } else {
    formattedGemma3OutputAnalysis.value = []
  }

}, { immediate: true })

// Art Style Description Parsing Function
const parseDescription = (text) => {  
  const lines = text.split('\n').filter(line => line.trim());  
  const description = {};  
  let currentKey = '';  
  
  lines.forEach(line => {  
    if (line.includes(':')) {  
      currentKey = line.split(':')[0].trim();  
      description[currentKey] = line.split(':')[1].trim();  
    }  
  });  
  
  return description;  
};

// Handle Window Size Changes
const handleResize = () => {
  // Re-render art style analysis chart
  if (styleChart && currentView.value === 'result') {
    styleChart.resize()
  }
  
  // Re-render example chart
  if (exampleChart && showAnalysisTips.value) {
    exampleChart.resize()
  }
}

// Clean up when component is unmounted
onUnmounted(() => {
  // Remove window resize event listener
  window.removeEventListener('resize', handleResize)
  
  // Destroy chart instances
  if (styleChart) {
    styleChart.dispose()
    styleChart = null
  }
  
  if (exampleChart) {
    exampleChart.dispose()
    exampleChart = null
  }
});

// Initialize Example Analysis Chart
const initExampleChart = () => {
  setTimeout(() => {
    const chartDom = document.getElementById('exampleStyleChart')
    if (!chartDom) return
    
    if (exampleChart) {
      exampleChart.dispose()
    }
    
    exampleChart = echarts.init(chartDom)
    const option = {
      tooltip: {
        trigger: 'item',
        formatter: '{b}: {c}%'
      },
      legend: {
        orient: 'vertical',
        right: '5%',
        top: 'middle',
        textStyle: {
          fontSize: 14
        }
      },
      series: [
        {
          name: 'Art Style Analysis',
          type: 'pie',
          radius: '60%',
          center: ['40%', '50%'],
          data: chartData.value,
          emphasis: {
            itemStyle: {
              shadowBlur: 10,
              shadowOffsetX: 0,
              shadowColor: 'rgba(0, 0, 0, 0.5)'
            }
          }
        }
      ]
    }
    exampleChart.setOption(option)
  }, 100)
}

onMounted(async () => {
  // AI analysis related initialization
  if (analysisResult.value) {
    currentView.value = 'result';
    if (analysisResult.value.ollama_output) {
      formattedGemma3OutputAnalysis.value = formatGemma3OutputAnalysis(analysisResult.value.ollama_output)
    }
    // Initialize art style analysis chart
    setTimeout(() => {
      initStyleChart()
    }, 300)
  }
  
  // Add window size change event listener
  window.addEventListener('resize', handleResize)
  
  // Initialize example chart (if dialog is already open)
  if (showAnalysisTips.value) {
    setTimeout(() => {
      initExampleChart()
    }, 300)
  }
  
  // Art style related initialization
  try {  
    // Load description file  
    const response = await fetch('/src/assets/ArtStyleDescription.txt');  
    const text = await response.text();  
    const styles = text.split(/\d+\./).filter(style => style.trim());  
    
    // Use import.meta.glob to dynamically import all images  
    const imageModules = import.meta.glob('/src/assets/pics/**/*.jpg', { eager: true });  
    
    artStyles.value = styles.map(style => {  
      const [name, ...descriptionLines] = style.trim().split('\n');  
      const description = parseDescription(descriptionLines.join('\n'));  
      const folderName = name.trim().replace(/\s+(?![^(]*\))/g, '_');  
      
      // Filter out images of the current style from imageModules  
      const styleImages = Object.keys(imageModules)  
        .filter(path => path.includes(`/pics/${folderName}/`))  
        .map(path => imageModules[path].default)  
        .slice(0, 5);  
      
      return {  
        name: name.trim(),  
        description,  
        images: styleImages  
      };  
    });  
  } catch (error) {  
    console.error('Error loading art styles:', error);  
  }
  
  // Analysis techniques related initialization
  initExampleChart();
});
</script>

<style scoped>
.ai-analysis-container {
  padding: 20px;
}

.main-content {
  width: 100%;
}

.ai-analysis-card {
  margin-bottom: 20px;
  border-radius: 8px;
  box-shadow: 0 2px 12px 0 rgba(0, 0, 0, 0.1);
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.ai-analysis-content {
  padding: 20px 0;
}

.ai-analysis-content ul {
  list-style-type: none;
  padding: 0;
  margin-bottom: 30px;
}

.gemma3output-item {
  margin: 15px 0;
}

.analysis-item-card {
  margin-bottom: 15px;
  border-radius: 8px;
}

.analysis-item-card h4 {
  color: #409EFF;
  margin-bottom: 10px;
}

.analysis-content {
  color: #606266;
  line-height: 1.6;
}

.upload-section {
  margin-top: 20px;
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

.analysis-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.analysis-card-header h4 {
  margin: 0;
  color: #409EFF;
}

.analysis-card-content {
  padding: 10px;
  background-color: #f8f9fa;
  border-radius: 4px;
}

.analysis-card-content pre {
  margin: 0;
  white-space: pre-wrap;
  word-wrap: break-word;
  font-family: monospace;
  color: #606266;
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

/* Highlighted text style */
.highlighted-text {
  font-weight: bold;
  background-color: rgba(255, 230, 0, 0.2);
  padding: 0 4px;
  border-radius: 3px;
  display: inline-block;
}


.processing-content h3 {
  margin: 20px 0 10px;
  color: #303133;
}

.processing-content p {
  color: #606266;
}

.result-actions {
  margin-top: 20px;
  text-align: center;
}

.chart-container {
  width: 100%;
  height: 400px;
  margin: 10px 0;
}

/* Combined analysis style */
.combined-analysis {
  display: flex;
  flex-direction: column;
  gap: 30px;
}

.gemma3output-analysis {
  width: 100%;
}

.style-analysis {
  width: 100%;
}

/* Main tab style */
.main-tabs {
  margin-bottom: 20px;
}

/* Art style related style */
.art-style-container {  
  padding: 0;
  margin: 0;
  width: 100%;
  display: grid;  
  gap: 10px;  
}

.art-style-card {  
  border-radius: 6px;  
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.15);
  width: 100%;
  margin: 0;
}

.art-style-content {  
  padding: 8px;
}

.image-grid {  
  display: grid;  
  grid-template-columns: repeat(5, 1fr);  
  gap: 6px;  
  margin-bottom: 8px;  
}

.style-image {  
  width: 100%;  
  height: 340px;  
  object-fit: cover;  
  border-radius: 4px;  
  cursor: pointer;  
  transition: all 0.3s ease-in-out;  
}

.style-image:hover {
  transform: scale(1.08);
  box-shadow: 0 8px 24px rgba(0, 0, 0, 0.2);
}

.style-description {  
  margin-top: 20px;  
}

.description-item {  
  margin-bottom: 15px;  
}

.description-item h4 {  
  margin: 0 0 5px 0;  
  color: #333;  
}

.description-item p {  
  margin: 0;  
  color: #666;  
  line-height: 1.5;  
}

.intro-card {
  border-radius: 6px;
  box-shadow: 0 4px 16px 0 rgba(0, 0, 0, 0.15);
  width: 100%;
  margin: 0;
  margin-bottom: 20px;
}

.intro-content {
  padding: 30px;
  text-align: center;
}

.intro-text {
  font-size: 24px;
  color: #2c3e50;
  margin: 0;
}

.how-to-analyze-container {
  padding: 30px;
  max-width: 1200px;
  margin: 0 auto;
}

.analyze-card {
  margin-bottom: 30px;
  border-radius: 12px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
}

.analyze-content {
  padding: 30px;
}

.analysis-section {
  margin-bottom: 30px;
  padding: 20px;
  background-color: #f8f9fa;
  border-radius: 12px;
  border-left: 6px solid #409EFF;
  transition: all 0.3s ease;
}

.analysis-section:hover {
  background-color: #ecf5ff;
  transform: translateX(10px);
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.analysis-section h3 {
  color: #2c3e50;
  margin-bottom: 15px;
  font-size: 1.3em;
}

.analysis-section p {
  color: #2c3e50;
  font-size: 1em;
  line-height: 1.6;
  margin: 0;
}

.example-image {
  margin-bottom: 30px;
  text-align: center;
}

.example-image .el-image {
  max-height: 400px;
  border-radius: 8px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
}

.intro-section {
  text-align: center;
  background-color: #f0f7ff;
  border-left: 6px solid #1890ff;
}

.art-style-gallery {
  margin-bottom: 30px;
}

.gallery-intro {
  text-align: center;
  color: #606266;
  margin-bottom: 20px;
}

.style-carousel-container {
  position: relative;
  display: flex;
  align-items: center;
  margin-bottom: 30px;
  padding: 0 10px;
  overflow: hidden;
}

.style-carousel-container::before,
.style-carousel-container::after {
  content: '';
  position: absolute;
  top: 0;
  width: 100px;
  height: 100%;
  z-index: 5;
  pointer-events: none;
}

.style-carousel-container::before {
  left: 0;
  background: linear-gradient(to right, rgba(255, 255, 255, 1) 0%, rgba(255, 255, 255, 0) 100%);
}

.style-carousel-container::after {
  right: 0;
  background: linear-gradient(to left, rgba(255, 255, 255, 1) 0%, rgba(255, 255, 255, 0) 100%);
}

/* Carousel style */
.style-carousel {
  display: flex;
  overflow-x: auto;
  scroll-behavior: smooth;
  scrollbar-width: none; /* Firefox */
  -ms-overflow-style: none; /* IE and Edge */
  padding: 20px 10px;
  width: 100%;
  position: relative;
}

/* Hide scrollbar */
.style-carousel::-webkit-scrollbar {
  display: none;
}

/* Carousel item style */
.style-carousel-item {
  flex: 0 0 auto;
  width: 280px;
  margin-right: 20px;
  position: relative;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
  transition: all 0.5s ease;
  opacity: 0.6;
  transform: none;
}

.style-carousel-item:nth-child(3n+2) {
  opacity: 1;
  transform: none;
  z-index: 2;
}

.style-carousel-item:nth-child(3n+1),
.style-carousel-item:nth-child(3n+3) {
  opacity: 0.8;
  transform: none;
  z-index: 1;
}

.style-carousel-item:hover {
  transform: translateY(-5px) scale(1.05);
  box-shadow: 0 8px 20px rgba(0, 0, 0, 0.2);
  opacity: 1;
  z-index: 3;
}

.carousel-arrow {
  position: absolute;
  top: 50%;
  transform: translateY(-50%);
  width: 40px;
  height: 40px;
  background-color: rgba(255, 255, 255, 0.8);
  border-radius: 50%;
  display: flex;
  justify-content: center;
  align-items: center;
  cursor: pointer;
  z-index: 10;
  box-shadow: 0 2px 12px rgba(0, 0, 0, 0.1);
  transition: all 0.3s ease;
}

.carousel-arrow:hover {
  background-color: #fff;
  box-shadow: 0 4px 16px rgba(0, 0, 0, 0.15);
}

.carousel-arrow-left {
  left: 10px;
}

.carousel-arrow-right {
  right: 10px;
}

.style-image-container {
  position: relative;
  width: 280px;
  height: 280px;
  overflow: hidden;
  margin: 0 auto;
}

.carousel-style-image {
  width: 100%;
  height: 100%;
  object-fit: cover;
  transition: all 0.5s ease;
  display: block;
}

.style-carousel-item:hover .carousel-style-image {
  transform: scale(1.1);
}

.style-name-label {
  position: absolute;
  bottom: 0;
  left: 0;
  width: 100%;
  background-color: rgba(0, 0, 0, 0.7);
  color: white;
  padding: 8px;
  text-align: center;
  font-size: 14px;
  border-bottom-left-radius: 4px;
  border-bottom-right-radius: 4px;
  opacity: 0;
  transition: opacity 0.3s ease;
}

.style-image-container:hover .style-name-label {
  opacity: 1;
}

.style-detail-dialog .el-dialog__body {
  padding: 20px;
}

:deep(.style-detail-dialog .el-dialog__header) {
  display: none;
}

:deep(.style-detail-dialog .el-dialog__body) {
  padding: 0;
  overflow: hidden;
}

.style-detail-content {
  display: flex;
  flex-direction: column;
  gap: 20px;
}

.style-images-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 25px;
  margin-bottom: 20px;
  padding: 15px;
}

.detail-style-image {
  width: 100%;
  height: 200px;
  object-fit: cover;
  border-radius: 4px;
  cursor: pointer;
  transition: all 0.3s ease;
  box-shadow: 0 4px 8px rgba(0, 0, 0, 0.1);
}

.detail-style-image:hover {
  transform: scale(1.15);
  box-shadow: 0 8px 16px rgba(0, 0, 0, 0.2);
  z-index: 10;
}

.style-description-detail {
  margin-top: 20px;
}

.description-detail-item {
  margin-bottom: 15px;
}

:deep(.el-image-viewer__wrapper) {
  .el-image-viewer__btn {
    display: none !important;
  }
  
  .el-image-viewer__actions {
    display: none !important;
  }
  
  .el-image-viewer__close {
    display: none !important;
  }
  
  .el-image-viewer__mask {
    background-color: rgba(0, 0, 0, 0.8);
  }
  
  .el-image-viewer__img {
    cursor: zoom-out;
  }
}

.description-detail-item h4 {
  margin: 0 0 5px 0;
  color: #409EFF;
}

.description-detail-item p {
  margin: 0;
  color: #606266;
  line-height: 1.5;
}

.learn-analysis-btn {
  position: fixed;
  bottom: 30px;
  right: 30px;
  z-index: 100;
  padding: 12px 20px;
  font-size: 16px;
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
  transition: all 0.3s ease;
}

.learn-analysis-btn:hover {
  transform: translateY(-5px);
  box-shadow: 0 6px 16px rgba(0, 0, 0, 0.2);
}

.analysis-tips-dialog {
  max-height: 90vh;
  margin-top: 0;
}

:deep(.el-dialog) {
  margin-top: 5vh !important;
}

:deep(.el-dialog__body) {
  max-height: calc(90vh - 120px);
  overflow-y: auto;
  padding: 20px 30px;
}

:deep(.el-dialog__header) {
  padding: 20px;
  margin: 0;
  border-bottom: 1px solid #ebeef5;
  background-color: #f5f7fa;
}

:deep(.el-dialog__title) {
  font-size: 20px;
  font-weight: bold;
  color: #303133;
}
</style>