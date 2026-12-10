import { Link } from 'react-router-dom'

export default function Landing() {
  return (
    <main>
      <h1>Mirrormate</h1>
      <p>Post what you are thinking and follow the people you care about.</p>
      <p>
        <Link to="/login">Log in</Link> | <Link to="/register">Sign up</Link>
      </p>
    </main>
  )
}
