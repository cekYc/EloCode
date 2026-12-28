import { useEffect, useState } from 'react';
import { Link, NavLink, useLocation } from 'react-router-dom';
import { LogOut, Menu, Moon, Sun, X } from 'lucide-react';
import { useAuth } from '../hooks/useAuth';
import { useTheme } from '../hooks/useTheme';
import { Avatar, Bounty } from './Badges';

const LINKS = [
  { to: '/arena', label: 'Arena' },
  { to: '/queue', label: 'Matchmaking' },
  { to: '/leaderboard', label: 'Leaderboard' },
  { to: '/anonymizer', label: 'Anonymizer' },
];

export default function Navbar() {
  const { user, loading, signOut } = useAuth();
  const [theme, toggleTheme] = useTheme();
  const [open, setOpen] = useState(false);
  const { pathname } = useLocation();
  useEffect(() => setOpen(false), [pathname]);

  return (
    <header className="navbar">
      <div className="container">
        <Link to="/" className="logo"><img src="/favicon.svg" alt="" width={28} height={28} /> EloCode</Link>
        <button className="icon-button nav-toggle" onClick={() => setOpen(!open)} aria-expanded={open} aria-label="Menu">
          {open ? <X size={20} /> : <Menu size={20} />}
        </button>

        <nav className={`nav-menu ${open ? 'open' : ''}`}>
          {LINKS.map((link) => <NavLink key={link.to} to={link.to} className="nav-link">{link.label}</NavLink>)}
          <div className="nav-account">
            {user ? (
              <>
                <span title="Your balance"><Bounty amount={user.tokens} /></span>
                <Link to={`/profile/${user.id}`} className="nav-user">
                  <Avatar name={user.username} size={28} /> {user.username}
                </Link>
                <button className="icon-button" onClick={signOut} title="Sign out" aria-label="Sign out"><LogOut size={18} /></button>
              </>
            ) : !loading && (
              <>
                <Link to="/login" className="nav-link">Sign in</Link>
                <Link to="/register" className="button primary compact">Create account</Link>
              </>
            )}
            <button className="icon-button" onClick={toggleTheme} title="Switch theme" aria-label={`Use the ${theme === 'dark' ? 'light' : 'dark'} theme`}>
              {theme === 'dark' ? <Sun size={18} /> : <Moon size={18} />}
            </button>
          </div>
        </nav>
      </div>
    </header>
  );
}
