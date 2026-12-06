import { useEffect, useState } from 'react'
import { api, BASE_API_URL, getToken } from '../../api'
import { useVulnFlags } from '../../VulnFlagsContext'
import ReviewItem from '../../components/ReviewItem'

// Attack #5 (Blind XSS): reviews with status "reported" are invisible on
// the public hotel page but show up here, in the admin-only moderation
// queue. If a reported review carries a payload and this page renders it
// unsafely, it fires for the admin -- the attacker never sees it happen.
//
// Attack #11 (Second-Order XSS): "Export as HTML" (bottom of page) reuses
// the same review data in a different context on the BACKEND
// (backend/internal/handlers/admin.go ExportHTML). Fixing #5 here does
// nothing for #11 -- it needs its own fix, in its own file.
export default function ModerationPage() {
  const { isVulnerable } = useVulnFlags()
  const [reviews, setReviews] = useState([])

  async function load() {
    setReviews(await api.adminAllReviews())
  }

  useEffect(() => {
    load().catch(console.error)
  }, [])

  async function handleDelete(id) {
    await api.adminDeleteReview(id)
    await load()
  }

  async function handleExport() {
    const res = await fetch(`${BASE_API_URL}/api/admin/export`, {
      headers: { Authorization: `Bearer ${getToken()}` },
    })
    const html = await res.text()
    const blob = new Blob([html], { type: 'text/html' })
    window.open(URL.createObjectURL(blob), '_blank')
  }

  const reported = reviews.filter((r) => r.status === 'reported')
  const visible = reviews.filter((r) => r.status === 'visible')

  return (
    <div className="container">
      <h1>Admin: Moderation</h1>

      <h2>Reported reviews ({reported.length})</h2>
      <p className="muted">Opening this section is what fires Blind XSS (#5), if a reported review carries a payload.</p>
      {reported.length === 0 && <p className="muted">Nothing reported right now.</p>}
      {reported.map((review) => (
        <div key={review.id}>
          <span className="badge vuln">Reported</span>
          <ReviewItem review={review} vulnerable={isVulnerable('blind_xss')} />
          <button className="danger" onClick={() => handleDelete(review.id)} style={{ marginBottom: 16 }}>
            Delete this review
          </button>
        </div>
      ))}

      <h2>All visible reviews ({visible.length})</h2>
      {visible.map((review) => (
        <div key={review.id}>
          <ReviewItem review={review} vulnerable={isVulnerable('blind_xss')} />
          <button className="danger" onClick={() => handleDelete(review.id)} style={{ marginBottom: 16 }}>
            Delete this review
          </button>
        </div>
      ))}

      <hr style={{ margin: '32px 0' }} />
      <h2>Export (Second-Order XSS, #11)</h2>
      <p className="muted">Generates an HTML report server-side. The fix for this lives in the Go backend, not here.</p>
      <button onClick={handleExport}>Export reviews as HTML report</button>
    </div>
  )
}
