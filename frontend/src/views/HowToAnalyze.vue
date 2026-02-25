<template>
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
          <div v-if="section.chart" id="styleAnalysisChart" class="chart-container"></div>
        </div>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue';
import * as echarts from 'echarts';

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
]);

const chartData = ref([
  { value: 91.9, name: 'Action painting' },
  { value: 5.1, name: 'Abstract Expressionism' },
  { value: 0.8, name: 'Color Field Painting' }
]);

const initChart = () => {
  const chartDom = document.getElementById('styleAnalysisChart');
  const myChart = echarts.init(chartDom);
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
  };
  myChart.setOption(option);
};

onMounted(() => {
  initChart();
});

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
]);
</script>

<style scoped>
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

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px;
}

.card-header h2 {
  font-size: 1.8em;
  color: #2c3e50;
  margin: 0;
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

.chart-container {
  width: 100%;
  height: 500px;
  margin-top: 20px;
  margin-bottom: 20px;
}

.intro-section {
  text-align: center;
  background-color: #f0f7ff;
  border-left: 6px solid #1890ff;
}

.intro-text {
  font-size: 1.2em;
  font-weight: 500;
  color: #1f2937;
  line-height: 1.8;
  letter-spacing: 0.5px;
}
</style>