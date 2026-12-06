import { useEffect, useState } from 'react'
import { useParams } from 'react-router-dom'
import { api } from '../api'
import { useAuth } from '../AuthContext'
import { useVulnFlags } from '../VulnFlagsContext'
import ReviewItem from '../components/ReviewItem'

export default function HotelDetailPage() {
  const { id } = useParams()
  const { user } = useAuth()
  const { isVulnerable } = useVulnFlags()
  const [hotel, setHotel] = useState(null)
  const [reviews, setReviews] = useState([])
  const [form, setForm] = useState({ rating: 5, title: '', body: '', photoCaption: '' })
  const [error, setError] = useState('')
  const [notice, setNotice] = useState('')

  async function load() {
    const [hotelData, reviewData] = await Promise.all([api.hotel(id), api.hotelReviews(id)])
    setHotel(hotelData)
    setReviews(reviewData || [])
  }

  useEffect(() => {
    load().catch(console.error)
  }, [id])

  async function handleSubmit(e) {
    e.preventDefault()
    setError('')
    try {
      await api.createReview(id, form)
      setForm({ rating: 5, title: '', body: '', photoCaption: '' })
      await load()
    } catch (err) {
      setError(err.message)
    }
  }

  async function handleReport(reviewId) {
    await api.reportReview(reviewId)
    setNotice('Review reported. It is now hidden from this public page -- an admin will see it in the moderation queue.')
    await load()
  }

  if (!hotel) return <p className="container">Loading...</p>

  return (
    <div className="container">
      <h1>{hotel.name}</h1>
      <p className="muted">{hotel.city}, {hotel.country}</p>
      <p>{hotel.description}</p>

      <h2>Reviews</h2>
      {notice && <p className="muted">{notice}</p>}
      {reviews.length === 0 && <p className="muted">No reviews yet.</p>}
      {reviews.map((review) => (
        <div key={review.id}>
          <ReviewItem review={review} vulnerable={isVulnerable('stored_xss')} />
          <button className="secondary" onClick={() => handleReport(review.id)} style={{ marginBottom: 16 }}>
            Report this review
          </button>
        </div>
      ))}

      {user ? (
        <div className="card">
          <h3>Leave a review</h3>
          {error && <p className="error">{error}</p>}
          <form onSubmit={handleSubmit}>
            <label>Rating</label>
            <select value={form.rating} onChange={(e) => setForm({ ...form, rating: Number(e.target.value) })}>
              {[5, 4, 3, 2, 1].map((n) => <option key={n} value={n}>{n} star{n > 1 ? 's' : ''}</option>)}
            </select>
            <label>Title</label>
            <input value={form.title} onChange={(e) => setForm({ ...form, title: e.target.value })} required />
            <label>Review</label>
            <textarea rows={4} value={form.body} onChange={(e) => setForm({ ...form, body: e.target.value })} required />
            <label>Photo caption (optional)</label>
            <input value={form.photoCaption} onChange={(e) => setForm({ ...form, photoCaption: e.target.value })} />
            <button type="submit">Submit review</button>
          </form>
        </div>
      ) : (
        <p className="muted">Log in to leave a review.</p>
      )}
    </div>
  )
}
