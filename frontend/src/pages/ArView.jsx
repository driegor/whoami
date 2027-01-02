import { Link } from 'react-router-dom'

export default function ArView() {
  return (
    <div className="page">
      <h1>AR View</h1>
      <p>Camera view will load here</p>
      <Link to="/results" className="btn">End Game</Link>
    </div>
  )
}
