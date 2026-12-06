import { useState } from 'react'
import { useAuth } from '../AuthContext'
import { api, BASE_API_URL } from '../api'

// Editing happens here (safe -- React never renders this data itself).
// The displayName and website you set are rendered UNSAFELY on the legacy
// jQuery profile page at http://localhost:3001/profile.html?id=<your id> --
// that's attack #6 (Attribute-Based XSS) and #8 (JavaScript URI XSS).
export default function ProfilePage() {
  const { user, refresh } = useAuth()
  const [form, setForm] = useState({
    displayName: user?.displayName || '',
    website: user?.website || '',
    bio: user?.bio || '',
  })
  const [saved, setSaved] = useState(false)

  async function handleSubmit(e) {
    e.preventDefault()
    await api.updateProfile(form)
    await refresh()
    setSaved(true)
  }

  if (!user) return null

  return (
    <div className="container">
      <h1>My Profile</h1>
      <div className="card">
        <form onSubmit={handleSubmit}>
          <label>Display name</label>
          <input value={form.displayName} onChange={(e) => setForm({ ...form, displayName: e.target.value })} />
          <label>Website</label>
          <input
            value={form.website}
            onChange={(e) => setForm({ ...form, website: e.target.value })}
            placeholder="https://example.com or javascript:alert(1) to test attack #8"
          />
          <label>Bio</label>
          <textarea rows={3} value={form.bio} onChange={(e) => setForm({ ...form, bio: e.target.value })} />
          <button type="submit">Save profile</button>
        </form>
        {saved && <p className="muted">Saved.</p>}
      </div>
      <p className="muted">
        View this profile on the legacy admin tool: {' '}
        <a href={`http://localhost:3001/profile.html?id=${user.id}`} target="_blank" rel="noreferrer">
          profile.html?id={user.id}
        </a>
      </p>
      <p className="muted">API base: {BASE_API_URL}</p>
    </div>
  )
}
