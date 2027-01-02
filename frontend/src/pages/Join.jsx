import { useState } from 'react'
import { useParams, useNavigate } from 'react-router-dom'

export default function Join() {
  const { roomCode } = useParams()
  const navigate = useNavigate()
  const [name, setName] = useState('')

  function handleJoin(e) {
    e.preventDefault()
    if (!name.trim()) return
    navigate(`/lobby/${roomCode}`, { state: { name: name.trim(), isHost: false } })
  }

  return (
    <div className="page">
      <h1 className="title-glow">WhoAmI?</h1>
      <p className="subtitle">Joining room <span className="glow-text" style={{ color: 'var(--neon-cyan)', fontFamily: 'monospace', fontWeight: 700 }}>{roomCode}</span></p>

      <form onSubmit={handleJoin} className="card">
        <input
          type="text"
          placeholder="Your name"
          value={name}
          onChange={(e) => setName(e.target.value)}
          className="input"
          maxLength={20}
          autoFocus
        />
        <button type="submit" disabled={!name.trim()} className="btn btn-glow">
          Join Game
        </button>
      </form>
    </div>
  )
}
