import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { api } from '../api'

export default function HotelsPage() {
  const [hotels, setHotels] = useState([])

  useEffect(() => {
    api.hotels().then(setHotels).catch(console.error)
  }, [])

  return (
    <div className="container">
      <h1>Hotels in the UK</h1>
      <p className="muted">Browse hotels, read reviews, and leave your own.</p>
      {hotels.map((hotel) => (
        <div className="card hotel-card" key={hotel.id}>
          <h3>{hotel.name}</h3>
          <p className="muted">{hotel.city}, {hotel.country}</p>
          <p>{hotel.description}</p>
          <Link to={`/hotels/${hotel.id}`}>View reviews &rarr;</Link>
        </div>
      ))}
    </div>
  )
}
