import React from 'react'
import ReactDOM from 'react-dom/client'
import { BrowserRouter } from 'react-router-dom'
import App from './App.jsx'
import { AuthProvider } from './AuthContext.jsx'
import { VulnFlagsProvider } from './VulnFlagsContext.jsx'
import './styles.css'

ReactDOM.createRoot(document.getElementById('root')).render(
  <React.StrictMode>
    <BrowserRouter>
      <AuthProvider>
        <VulnFlagsProvider>
          <App />
        </VulnFlagsProvider>
      </AuthProvider>
    </BrowserRouter>
  </React.StrictMode>,
)
