import { defineStore } from 'pinia'

export const useEvaluationStore = defineStore('evaluation', {
  state: () => ({
    currentView: 'upload',
    comparisonResult: '',
    formData: {
      contentDescription: '',
      colorTone: '',
      paintingTechniques: '',
      emotionalExpression: '',
      compositionAnalysis: '',
      historicalCulturalBackground: '',
      artStylePrediction: ''
    }
  }),
  actions: {
    setCurrentView(view) {
      this.currentView = view
    },
    setFormData(data) {
      this.formData = data
    },
    setEvaluationResult({ comparisonResult, currentView, formData }) {
      this.comparisonResult = comparisonResult
      this.currentView = currentView
      this.formData = formData
    },
    clearEvaluationResult() {
      this.comparisonResult = ''
      this.currentView = 'upload'
      this.formData = {
        contentDescription: '',
        colorTone: '',
        paintingTechniques: '',
        emotionalExpression: '',
        compositionAnalysis: '',
        historicalCulturalBackground: '',
        artStylePrediction: ''
      }
    }
  }
})