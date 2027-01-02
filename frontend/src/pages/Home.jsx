import { Link } from 'react-router-dom'

export default function Home() {
  return (
    <div className="page">
      <h1>WhoAmI?</h1>
      <p>The augmented reality guessing game</p>
      <div className="actions">
        <Link to="/lobby" className="btn">Create Room</Link>
        <Link to="/lobby" className="btn btn-secondary">Join Room</Link>
      </div>
    </div>
  )
}
