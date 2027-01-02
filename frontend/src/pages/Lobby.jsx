import { useState, useEffect, useCallback } from 'react'
import { useParams, useLocation, useNavigate } from 'react-router-dom'
import useWebSocket from '../hooks/useWebSocket'

export default function Lobby() {
  const { roomCode } = useParams()
  const location = useLocation()
  const navigate = useNavigate()
  const { name, isHost } = location.state || {}

  const [copied, setCopied] = useState(false)
  const { connect, joinRoom, startGame, players, gameState, error, connected } = useWebSocket()

  useEffect(() => {
    if (!name) {
      navigate('/')
      return
    }
    connect()
  }, [name, navigate, connect])

  useEffect(() => {
    if (connected) {
      joinRoom(roomCode, name)
    }
  }, [connected, joinRoom, roomCode, name])

  const joinLink = `${window.location.origin}/join/${roomCode}`

  const copyLink = useCallback(() => {
    navigator.clipboard.writeText(joinLink)
    setCopied(true)
    setTimeout(() => setCopied(false), 2000)
  }, [joinLink])

  const handleStartGame = useCallback(() => {
    startGame(roomCode)
  }, [startGame, roomCode])

  if (!name) return null

  if (gameState === 'playing') {
    return (
      <div className="page">
        <h1 className="title-glow">Game On!</h1>
        <p className="subtitle">The game is in progress</p>
        <div className="card">
          <p className="card-title">Players</p>
          <ul className="player-list">
            {players.map((p) => (
              <li key={p.marker_id} className="player-item">
                <span className="player-marker">{p.marker_id}</span>
                <span className="player-name">{p.name}</span>
              </li>
            ))}
          </ul>
        </div>
      </div>
    )
  }

  return (
    <div className="page">
      <div className="room-header">
        <p className="room-label">Room Code</p>
        <h2 className="room-code glow-text">{roomCode}</h2>
        <button onClick={copyLink} className="btn-link">
          {copied ? 'Copied!' : 'Copy invite link'}
        </button>
        {isHost && <span className="badge">Host</span>}
      </div>

      {error && <div className="error-msg">{error}</div>}

      <div className="card">
        <p className="card-title">Players</p>
        {players.length === 0 ? (
          <p className="waiting">Connecting...</p>
        ) : (
          <ul className="player-list">
            {players.map((p) => (
              <li key={p.marker_id} className="player-item">
                <span className="player-marker">{p.marker_id}</span>
                <span className="player-name">{p.name}</span>
              </li>
            ))}
          </ul>
        )}

        {isHost && (
          <button onClick={handleStartGame} className="btn btn-glow" disabled={players.length < 2}>
            Start Game
          </button>
        )}
      </div>
    </div>
  )
}
