import { BrowserRouter, Navigate, Route, Routes, useParams } from 'react-router-dom';
import LiveNotifications from './components/LiveNotifications';
import Navbar from './components/Navbar';
import { AuthProvider } from './hooks/useAuth';
import { LiveProvider } from './hooks/useLive';
import { ToastProvider } from './hooks/useToasts';
import Arena from './pages/Arena';
import { SignIn, SignUp } from './pages/Auth';
import Landing from './pages/Landing';
import Leaderboard from './pages/Leaderboard';
import MaskCode from './pages/MaskCode';
import NewQuestion from './pages/NewQuestion';
import NotFound from './pages/NotFound';
import Profile from './pages/Profile';
import QuestionDetail from './pages/QuestionDetail';
import Queue from './pages/Queue';

export default function App() {
  return (
    <BrowserRouter>
      <AuthProvider>
        <LiveProvider>
          <ToastProvider>
            <LiveNotifications />
            <Navbar />
            <main>
              <Routes>
                <Route path="/" element={<Landing />} />
                <Route path="/arena" element={<Arena />} />
                <Route path="/arena/new" element={<NewQuestion />} />
                <Route path="/arena/:id" element={<ById page={QuestionDetail} />} />
                <Route path="/leaderboard" element={<Leaderboard />} />
                <Route path="/profile/:id" element={<ById page={Profile} />} />
                <Route path="/mask" element={<MaskCode />} />
                <Route path="/anonymizer" element={<Navigate to="/mask" replace />} />
                <Route path="/queue" element={<Queue />} />
                <Route path="/login" element={<SignIn />} />
                <Route path="/register" element={<SignUp />} />
                <Route path="*" element={<NotFound />} />
              </Routes>
            </main>
          </ToastProvider>
        </LiveProvider>
      </AuthProvider>
    </BrowserRouter>
  );
}

/** Gives a page the id from the URL and a fresh start whenever that id changes. */
function ById({ page: Page }: { page: React.ComponentType<{ id: string }> }) {
  const { id = '' } = useParams();
  return <Page key={id} id={id} />;
}
