import { Routes, Route } from 'react-router-dom'
import NavBar from './components/NavBar'
import { RequireAuth, RequireAdmin } from './components/RouteGuards'

import HotelsPage from './pages/HotelsPage'
import HotelDetailPage from './pages/HotelDetailPage'
import SearchPage from './pages/SearchPage'
import ClientSideDemoPage from './pages/ClientSideDemoPage'
import SelfXssPage from './pages/SelfXssPage'
import MyReviewsPage from './pages/MyReviewsPage'
import ProfilePage from './pages/ProfilePage'
import LoginPage from './pages/LoginPage'
import RegisterPage from './pages/RegisterPage'
import ModerationPage from './pages/admin/ModerationPage'
import VulnFlagsPage from './pages/admin/VulnFlagsPage'

export default function App() {
  return (
    <>
      <NavBar />
      <Routes>
        <Route path="/" element={<HotelsPage />} />
        <Route path="/hotels/:id" element={<HotelDetailPage />} />
        <Route path="/search" element={<SearchPage />} />
        <Route path="/client-demos" element={<ClientSideDemoPage />} />
        <Route path="/self-xss" element={<SelfXssPage />} />
        <Route path="/login" element={<LoginPage />} />
        <Route path="/register" element={<RegisterPage />} />

        <Route path="/my-reviews" element={<RequireAuth><MyReviewsPage /></RequireAuth>} />
        <Route path="/profile" element={<RequireAuth><ProfilePage /></RequireAuth>} />

        <Route path="/admin/moderation" element={<RequireAdmin><ModerationPage /></RequireAdmin>} />
        <Route path="/admin/vuln-flags" element={<RequireAdmin><VulnFlagsPage /></RequireAdmin>} />
      </Routes>
    </>
  )
}
