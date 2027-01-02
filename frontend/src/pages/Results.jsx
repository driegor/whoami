import { Link } from 'react-router-dom'

export default function Results() {
  return (
    <div className="page">
      <h1>Results</h1>
      <p>Game over!</p>
      <Link to="/" className="btn">Play Again</Link>
    </div>
  )
}
