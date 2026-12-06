import { Link, useNavigate } from 'react-router-dom'
import { useAuth } from '../AuthContext'

export default function NavBar() {
  const { user, logout } = useAuth()
  const navigate = useNavigate()

  function handleLogout() {
    logout()
    navigate('/')
  }

  return (
    <nav className="navbar">
      <Link to="/"><b>UK Hotel Reviews</b></Link>
      <Link to="/search">Search</Link>
      {user && <Link to="/my-reviews">My Reviews</Link>}
      {user && <Link to="/profile">Profile</Link>}
      {user?.role === 'admin' && <Link to="/admin/moderation">Admin: Moderation</Link>}
      {user?.role === 'admin' && <Link to="/admin/vuln-flags">Admin: Attack Lab</Link>}
      <span className="spacer" />
      {!user && <Link to="/login">Log in</Link>}
      {!user && <Link to="/register">Register</Link>}
      {user && (
        <>
          <span className="muted" style={{ color: '#ccc' }}>
            {user.displayName || user.email} ({user.role})
          </span>
          <a href="#" onClick={(e) => { e.preventDefault(); handleLogout() }}>Log out</a>
        </>
      )}
    </nav>
  )
}
