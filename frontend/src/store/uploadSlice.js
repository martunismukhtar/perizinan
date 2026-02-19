import { createSlice } from '@reduxjs/toolkit'

const initialState = {
  files: [],
  currentFile: null,
  uploadProgress: 0,
  isUploading: false,
  error: null,
}

const uploadSlice = createSlice({
  name: 'upload',
  initialState,
  reducers: {
    uploadStart: (state) => {
      state.isUploading = true
      state.uploadProgress = 0
      state.error = null
    },
    uploadProgress: (state, action) => {
      state.uploadProgress = action.payload
    },
    uploadSuccess: (state, action) => {
      state.isUploading = false
      state.uploadProgress = 100
      state.files.push(action.payload)
      state.currentFile = action.payload
    },
    uploadFailure: (state, action) => {
      state.isUploading = false
      state.error = action.payload
    },
    setCurrentFile: (state, action) => {
      state.currentFile = action.payload
    },
    setFiles: (state, action) => {
      state.files = action.payload
    },
  },
})

export const {
  uploadStart,
  uploadProgress,
  uploadSuccess,
  uploadFailure,
  setCurrentFile,
  setFiles,
} = uploadSlice.actions

export default uploadSlice.reducer
