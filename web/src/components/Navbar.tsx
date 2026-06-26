import { Link, useLocation } from 'react-router-dom';
import { useAuth } from '../hooks/useAuth';
import { Swords, Trophy, User, LogOut, Zap, Menu, X, Shield, Radio, Coins } from 'lucide-react';
import { useState } from 'react';
import './Navbar.css';

export default function Navbar() {
  const { user, logout } = useAuth();
  const location = useLocation();
  const [mobileOpen, setMobileOpen] = useState(false);

  const navLinks = [
    { to: '/arena', label: 'Arena', icon: <Swords size={18} /> },
    { to: '/leaderboard', label: 'Leaderboard', icon: <Trophy size={18} /> },
    { to: '/anonymizer', label: 'Anonymizer', icon: <Shield size={18} /> },
    { to: '/queue', label: 'Queue', icon: <Radio size={18} /> },
  ];

  return (
    <nav className="navbar">
      <div className="navbar-inner container">
        <Link to="/" className="navbar-logo">
          <div className="logo-icon"><Zap size={22} /></div>
          <span className="logo-text">Elo<span className="logo-highlight">Code</span></span>
        </Link>

        <div className={`navbar-links ${mobileOpen ? 'open' : ''}`}>
          {navLinks.map(l => (
            <Link key={l.to} to={l.to} className={`nav-link ${location.pathname === l.to ? 'active' : ''}`} onClick={() => setMobileOpen(false)}>
              {l.icon} {l.label}
            </Link>
          ))}

          {user ? (
            <div className="nav-user">
              <span className="nav-balance" title="Bounty balance">
                <Coins size={14} /> {user.tokens.toLocaleString()}
              </span>
              <Link to={`/profile/${user.id}`} className="nav-profile" onClick={() => setMobileOpen(false)}>
                <img src={user.avatarUrl} alt={user.username} className="nav-avatar" />
                <span className="nav-username">{user.username}</span>
                <span className={`nav-rank rank-${user.rank.toLowerCase()}`}>{user.globalElo}</span>
              </Link>
              <button className="btn btn-ghost btn-icon" onClick={logout} title="Logout"><LogOut size={18} /></button>
            </div>
          ) : (
            <div className="nav-auth">
              <Link to="/login" className="btn btn-ghost btn-sm" onClick={() => setMobileOpen(false)}>Login</Link>
              <Link to="/register" className="btn btn-primary btn-sm" onClick={() => setMobileOpen(false)}>Join Arena</Link>
            </div>
          )}
        </div>

        <button className="navbar-mobile-toggle" onClick={() => setMobileOpen(!mobileOpen)}>
          {mobileOpen ? <X size={24} /> : <Menu size={24} />}
        </button>
      </div>
    </nav>
  );
}
