import { useEffect, useState } from 'react'
import { api } from '../api'
import { useVulnFlags } from '../VulnFlagsContext'
import ReviewItem from '../components/ReviewItem'

export default function MyReviewsPage() {
  const { isVulnerable } = useVulnFlags()
  const [reviews, setReviews] = useState([])

  async function load() {
    setReviews(await api.myReviews())
  }

  useEffect(() => {
    load().catch(console.error)
  }, [])

  async function handleDelete(id) {
    await api.deleteReview(id)
    await load()
  }

  return (
    <div className="container">
      <h1>My Reviews</h1>
      {reviews.length === 0 && <p className="muted">You haven't written any reviews yet.</p>}
      {reviews.map((review) => (
        <div key={review.id}>
          {review.status === 'reported' && <span className="badge vuln">Reported &mdash; hidden from public page</span>}
          <ReviewItem review={review} vulnerable={isVulnerable('stored_xss')} />
          <button className="danger" onClick={() => handleDelete(review.id)} style={{ marginBottom: 16 }}>
            Delete my review
          </button>
        </div>
      ))}
    </div>
  )
}
