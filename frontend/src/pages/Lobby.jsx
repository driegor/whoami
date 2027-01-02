import { Link } from 'react-router-dom'

export default function Lobby() {
  return (
    <div className="page">
      <h1>Lobby</h1>
      <p>Waiting for players...</p>
      <Link to="/ar" className="btn">Start Game</Link>
    </div>
  )
}
