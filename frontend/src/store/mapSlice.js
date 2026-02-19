import { createSlice } from '@reduxjs/toolkit'

const initialState = {
  center: [106.8456, -6.2088],
  zoom: 12,
  selectedLayer: null,
  drawingMode: null,
  drawingGeometry: null,
  isDrawing: false,
}

const mapSlice = createSlice({
  name: 'map',
  initialState,
  reducers: {
    setCenter: (state, action) => {
      state.center = action.payload
    },
    setZoom: (state, action) => {
      state.zoom = action.payload
    },
    setSelectedLayer: (state, action) => {
      state.selectedLayer = action.payload
    },
    setDrawingMode: (state, action) => {
      state.drawingMode = action.payload
    },
    setDrawingGeometry: (state, action) => {
      state.drawingGeometry = action.payload
    },
    setIsDrawing: (state, action) => {
      state.isDrawing = action.payload
    },
    resetDrawing: (state) => {
      state.drawingMode = null
      state.drawingGeometry = null
      state.isDrawing = false
    },
  },
})

export const {
  setCenter,
  setZoom,
  setSelectedLayer,
  setDrawingMode,
  setDrawingGeometry,
  setIsDrawing,
  resetDrawing,
} = mapSlice.actions

export default mapSlice.reducer
