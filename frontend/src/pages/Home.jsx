import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { createRoom } from '../api/http'

export default function Home() {
  const navigate = useNavigate()
  const [name, setName] = useState('')
  const [error, setError] = useState(null)
  const [loading, setLoading] = useState(false)

  async function handleCreate(e) {
    e.preventDefault()
    if (!name.trim()) return
    setLoading(true)
    setError(null)
    try {
      const room = await createRoom(name.trim())
      navigate(`/lobby/${room.code}`, { state: { name: name.trim(), isHost: true } })
    } catch (err) {
      setError(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="page">
      <h1 className="title-glow">WhoAmI?</h1>
      <p className="subtitle">The augmented reality guessing game</p>

      {error && <div className="error-msg">{error}</div>}

      <form onSubmit={handleCreate} className="card">
        <input
          type="text"
          placeholder="Your name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="input"
          maxLength={20}
          autoFocus
        />
        <button type="submit" disabled={loading || !name.trim()} className="btn btn-glow">
          {loading ? 'Creating...' : 'Create Room'}
        </button>
      </form>
    </div>
  )
}
