import { defineStore } from 'pinia'

export const useAnalysisStore = defineStore('analysis', {
  state: () => ({
    analysisResult: null
  }),
  actions: {
    setAnalysisResult(result) {
      this.analysisResult = result
    },
    clearAnalysisResult() {
      this.analysisResult = null
    }
  },
  persist: true
})