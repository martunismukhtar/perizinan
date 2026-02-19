import { createSlice } from '@reduxjs/toolkit'

const initialState = {
  currentAnalysis: null,
  results: [],
  conflicts: [],
  recommendations: [],
  isAnalyzing: false,
  error: null,
}

const analysisSlice = createSlice({
  name: 'analysis',
  initialState,
  reducers: {
    analysisStart: (state) => {
      state.isAnalyzing = true
      state.error = null
    },
    analysisSuccess: (state, action) => {
      state.isAnalyzing = false
      state.currentAnalysis = action.payload
      state.results = action.payload.results || []
      state.conflicts = action.payload.conflicts || []
      state.recommendations = action.payload.recommendations || []
    },
    analysisFailure: (state, action) => {
      state.isAnalyzing = false
      state.error = action.payload
    },
    setCurrentAnalysis: (state, action) => {
      state.currentAnalysis = action.payload
    },
    resetAnalysis: (state) => {
      state.currentAnalysis = null
      state.results = []
      state.conflicts = []
      state.recommendations = []
    },
  },
})

export const {
  analysisStart,
  analysisSuccess,
  analysisFailure,
  setCurrentAnalysis,
  resetAnalysis,
} = analysisSlice.actions

export default analysisSlice.reducer
