import { Link } from 'react-router-dom'
import { ArrowRight, Compass, MessageCircle, Users } from 'lucide-react'

export default function Landing() {
  return (
    <main className="landing-page">
      <header className="landing-nav">
        <Link className="brand" to="/" aria-label="Mirrormate"><span className="brand-mark">m</span><span>mirrormate</span></Link>
        <nav aria-label="Account navigation"><Link to="/login">Sign in</Link><Link className="button button-primary" to="/register">Join Mirrormate <ArrowRight size={15} /></Link></nav>
      </header>
      <section className="landing-hero">
        <img src="https://images.unsplash.com/photo-1521737711867-e3b97375f902?auto=format&fit=crop&w=2000&q=85" alt="Colleagues sharing ideas around a table" />
        <div className="landing-overlay" />
        <div className="landing-hero-copy"><span className="landing-kicker">A COMMUNITY FOR WHAT COMES NEXT</span><h1>Mirrormate</h1><p>Make room for good work, honest perspective, and the people who make both better.</p><div className="landing-hero-actions"><Link className="button button-primary" to="/register">Find your people <ArrowRight size={16} /></Link><Link className="landing-secondary-link" to="/login">I already have an account</Link></div></div>
        <span className="landing-image-credit">A little more human, by design.</span>
      </section>
      <section className="landing-intro"><div><span className="eyebrow">A BETTER KIND OF NETWORK</span><h2>Build connections around the work that matters.</h2></div><div className="landing-values"><article><span><Users size={17} /></span><h3>People, not profiles</h3><p>Meet thoughtful people with room for real conversation.</p></article><article><span><MessageCircle size={17} /></span><h3>Perspective, shared</h3><p>Learn from the everyday insights people bring to their work.</p></article><article><span><Compass size={17} /></span><h3>Your next direction</h3><p>Find ideas and connections that open a new point of view.</p></article></div></section>
      <footer className="landing-footer"><span>?? 2026 Mirrormate</span><span>Thoughtful work starts with a conversation.</span></footer>
    </main>
  )
}
