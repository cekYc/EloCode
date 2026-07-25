import { BrowserRouter, Routes, Route } from 'react-router-dom';
import { AuthProvider } from './hooks/useAuth';
import { NotificationProvider } from './hooks/useNotifications';
import Navbar from './components/Navbar';
import NotificationHost from './components/NotificationHost';
import Landing from './pages/Landing';
import Arena from './pages/Arena';
import QuestionDetail from './pages/QuestionDetail';
import Leaderboard from './pages/Leaderboard';
import Profile from './pages/Profile';
import { Login, Register } from './pages/Auth';
import Anonymizer from './pages/Anonymizer';
import MatchQueue from './pages/MatchQueue';
import CreateQuestion from './pages/CreateQuestion';

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <Navbar />
        <main style={{ flex: 1 }}>
          <Routes>
            <Route path="/" element={<Landing />} />
            <Route path="/arena" element={<Arena />} />
            <Route path="/arena/new" element={<CreateQuestion />} />
            <Route path="/arena/:id" element={<QuestionDetail />} />
            <Route path="/leaderboard" element={<Leaderboard />} />
            <Route path="/profile/:id" element={<Profile />} />
            <Route path="/login" element={<Login />} />
            <Route path="/register" element={<Register />} />
            <Route path="/anonymizer" element={<Anonymizer />} />
            <Route path="/queue" element={<MatchQueue />} />
          </Routes>
        </main>
      </AuthProvider>
    </BrowserRouter>
  );
}
