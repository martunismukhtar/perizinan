import { configureStore } from '@reduxjs/toolkit'
import authReducer from './authSlice'
import mapReducer from './mapSlice'
import uploadReducer from './uploadSlice'
import analysisReducer from './analysisSlice'

export const store = configureStore({
  reducer: {
    auth: authReducer,
    map: mapReducer,
    upload: uploadReducer,
    analysis: analysisReducer,
  },
})

export default store
