import React from 'react'
import { BrowserRouter as Router, Routes, Route, Navigate } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { Provider } from 'react-redux'
import { store } from './store'
import MainLayout from './layouts/MainLayout'
import Dashboard from './pages/Dashboard'
import Upload from './pages/Upload'
import Drawing from './pages/Drawing'
import Analysis from './pages/Analysis'
import Results from './pages/Results'
import Login from './pages/Login'

// Create a client
const queryClient = new QueryClient()

function App() {
  return (
    <Provider store={store}>
      <QueryClientProvider client={queryClient}>
        <Router>
          <Routes>
            <Route path="/login" element={<Login />} />
            <Route path="/" element={<MainLayout />}>
              <Route index element={<Navigate to="/dashboard" replace />} />
              <Route path="dashboard" element={<Dashboard />} />
              <Route path="upload" element={<Upload />} />
              <Route path="drawing" element={<Drawing />} />
              <Route path="analysis" element={<Analysis />} />
              <Route path="results" element={<Results />} />
            </Route>
          </Routes>
        </Router>
      </QueryClientProvider>
    </Provider>
  )
}

export default App
