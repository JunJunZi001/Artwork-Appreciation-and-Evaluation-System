<template>  
  <div class="art-style-container">  
    <el-card class="intro-card">
      <div class="intro-content">
        <p class="intro-text">These 27 artistic styles encompass the vast majority of artworks</p>
      </div>
    </el-card>
    <el-card v-for="(style, index) in artStyles" :key="index" class="art-style-card">  
      <template #header>  
        <div class="card-header">  
          <h2>{{ style.name }}</h2>  
        </div>  
      </template>  
      <div class="art-style-content">  
        <div class="image-grid">  
          <el-image  
            v-for="(image, imageIndex) in style.images"  
            :key="imageIndex"  
            :src="image"  
            fit="cover"  
            class="style-image"
            :preview-src-list="style.images"
            :initial-index="imageIndex"
            :preview-teleported="true"
            :preview-options="{ zoomRate: 1, closeOnPressEscape: true, maskClosable: true, controls: false }"
          />  
        </div>  
        <div class="style-description">  
          <div v-for="(text, key) in style.description" :key="key" class="description-item">  
            <h4>{{ key }}:</h4>  
            <p>{{ text }}</p>  
          </div>  
        </div>  
      </div>  
    </el-card>  
  </div>  
</template>  

<script setup>  
import { ref, onMounted } from 'vue';  

const artStyles = ref([]);  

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

onMounted(async () => {  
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
});  
</script>  

<style scoped>  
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
</style>